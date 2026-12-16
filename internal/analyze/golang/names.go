package golang

import (
	"context"
	"go/ast"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// symbolKind is what a name refers to, as far as the syntax and the project
// table can tell.
type symbolKind int

const (
	symUnknown symbolKind = iota
	symType
	symFunction
	symConstant
	symStdlib
	symThirdParty
)

// symbol is a resolved name. key is "importpath.Name" for a project name and
// the import path for a package outside the project.
type symbol struct {
	kind symbolKind
	key  string
}

// projectKey returns the table key of the project name that the symbol
// resolves, spelled name.
func (s symbol) projectKey(name string) analyze.UnitKey {
	return analyze.UnitKey{Scope: strings.TrimSuffix(s.key, "."+name), Name: name}
}

// names resolves the names of one file: unqualified names in the package
// scope, qualified names through the imports. ctx is the run the file is
// resolved in.
type names struct {
	ctx      context.Context
	file     *ast.File
	scope    string
	table    *analyze.Table
	internal internalPaths
	imports  *importSet
	topLevel map[any]bool
}

// newNames returns the resolver of the names of src in the run of ctx.
func newNames(ctx context.Context, src *source, table *analyze.Table) *names {
	return &names{
		ctx:      ctx,
		file:     src.file,
		scope:    src.scope,
		table:    table,
		internal: src.internal,
		imports:  importsOf(src.file, table),
		topLevel: topLevelDecls(src.file),
	}
}

// stopped reports whether the run ended, so no more names are followed.
func (s *names) stopped() bool {
	return s.ctx.Err() != nil
}

// ident resolves an unqualified name. go/parser binds a name declared in the
// file; a name it leaves unbound is declared in another file of the package,
// in a dot import, or by the language.
func (s *names) ident(id *ast.Ident) symbol {
	if id.Obj != nil {
		return s.fileLevel(id)
	}
	if sym := s.inScope(s.scope, id.Name); sym.kind != symUnknown {
		return sym
	}
	return s.dotImported(id.Name)
}

// fileLevel resolves a name bound in the file. Only a top-level declaration
// is a project name: a local, a parameter, a field or a local type is not.
func (s *names) fileLevel(id *ast.Ident) symbol {
	if !s.topLevel[id.Obj.Decl] {
		return symbol{}
	}
	return symbol{kind: objectKind(id.Obj.Kind), key: qualify(s.scope, id.Name)}
}

// inScope looks name up among the declarations of scope.
func (s *names) inScope(scope, name string) symbol {
	for _, d := range s.table.Lookup(scope, name) {
		if kind := declKinds[d.Kind]; kind != symUnknown {
			return symbol{kind: kind, key: qualify(scope, name)}
		}
	}
	return symbol{}
}

// dotImported looks name up in the packages a dot import opens.
func (s *names) dotImported(name string) symbol {
	for _, importPath := range s.imports.dots {
		if sym := s.inScope(importPath, name); sym.kind != symUnknown {
			return sym
		}
	}
	return symbol{}
}

// qualified resolves `pkg.Name`. ok is false when the qualifier is not an
// import: a local, a field or anything bound in the file shadows the package.
func (s *names) qualified(sel *ast.SelectorExpr) (sym symbol, ok bool) {
	qualifier, isIdent := sel.X.(*ast.Ident)
	if !isIdent || qualifier.Obj != nil {
		return symbol{}, false
	}
	importPath, ok := s.imports.pathOf(qualifier.Name)
	if !ok {
		return symbol{}, false
	}
	return s.member(importPath, sel.Sel.Name), true
}

// member resolves name in the package at importPath. A project package is
// read from the table; a package outside it is classified as a whole. An
// internal package the table does not have stays unknown: it is a doubt, and
// a doubt counts nothing.
func (s *names) member(importPath, name string) symbol {
	switch {
	case s.table.HasScope(importPath):
		return s.inScope(importPath, name)
	case s.internal.contains(importPath):
		return symbol{}
	default:
		return outsidePackage(importPath)
	}
}

// outsidePackage classifies a package that is not in the project table.
func outsidePackage(importPath string) symbol {
	if isStdlib(importPath) {
		return symbol{kind: symStdlib, key: importPath}
	}
	return symbol{kind: symThirdParty, key: importPath}
}

// objectKind maps the kind go/parser gives a top-level object.
func objectKind(kind ast.ObjKind) symbolKind {
	switch kind {
	case ast.Typ:
		return symType
	case ast.Fun:
		return symFunction
	default:
		return symConstant
	}
}

// declKinds maps the kind of a table entry; any other kind is symUnknown.
var declKinds = map[analyze.DeclKind]symbolKind{
	analyze.DeclType:     symType,
	analyze.DeclFunction: symFunction,
	analyze.DeclConstant: symConstant,
}

// qualify joins a scope and a name into a project key.
func qualify(scope, name string) string {
	return scope + "." + name
}

// couplingKey is the coupling key of a type unit.
func couplingKey(key analyze.UnitKey) string {
	return qualify(key.Scope, key.Name)
}

// topLevelDecls indexes the nodes go/parser records as the declaration of a
// top-level object: type specs, value specs and functions.
func topLevelDecls(file *ast.File) map[any]bool {
	out := map[any]bool{}
	for _, decl := range file.Decls {
		markTopLevel(out, decl)
	}
	return out
}

// markTopLevel adds the declaring nodes of one top-level declaration.
func markTopLevel(out map[any]bool, decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		out[d] = true
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			out[spec] = true
		}
	}
}
