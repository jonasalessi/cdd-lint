package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// initFunc is the package initializer, which nothing can name.
const initFunc = "init"

// declField is the table kind of a struct field, "<Type>.<field>", which only
// the Go analyzer reads.
const declField analyze.DeclKind = "field"

// declarationsOf lists the top-level names of a file for the project table:
// its package clause, each type, each field of its structs under
// "<Type>.<field>", each function, each method under "<Type>.<Method>", and
// each package-level const and var. A field or a method name holds a dot,
// so it never collides with an identifier a reference can spell.
func declarationsOf(src *source) []analyze.Declaration {
	out := packageClause(src)
	for _, decl := range src.file.Decls {
		out = append(out, declarationsIn(decl, src.scope)...)
	}
	return out
}

// declarationsIn lists the names one top-level declaration introduces.
func declarationsIn(decl ast.Decl, scope string) []analyze.Declaration {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return funcDeclaration(d, scope)
	case *ast.GenDecl:
		return genDeclarations(d, scope)
	}
	return nil
}

// funcDeclaration lists a function or a method. An init function and a
// receiver that names no type introduce nothing.
func funcDeclaration(fn *ast.FuncDecl, scope string) []analyze.Declaration {
	name := funcName(fn)
	if name == "" {
		return nil
	}
	return []analyze.Declaration{{Scope: scope, Name: name, Kind: analyze.DeclFunction}}
}

// funcName is the table name of a function: its name, or "<Type>.<Method>".
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil {
		return freeFuncName(fn)
	}
	if owner := receiverName(fn); owner != "" {
		return methodKey(owner, fn.Name.Name)
	}
	return ""
}

// freeFuncName is the name of a function without a receiver, or "" for init.
func freeFuncName(fn *ast.FuncDecl) string {
	if fn.Name.Name == initFunc {
		return ""
	}
	return fn.Name.Name
}

// methodKey is the table name of method on the type typeName.
func methodKey(typeName, method string) string {
	return typeName + "." + method
}

// genDeclarations lists the types, consts and vars of a `type`, `const` or
// `var` declaration.
func genDeclarations(gen *ast.GenDecl, scope string) []analyze.Declaration {
	var out []analyze.Declaration
	for _, spec := range gen.Specs {
		out = append(out, specDeclarations(spec, scope)...)
	}
	return out
}

// specDeclarations lists the names one type spec or value spec declares.
func specDeclarations(spec ast.Spec, scope string) []analyze.Declaration {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return typeDeclarations(s, scope)
	case *ast.ValueSpec:
		return valueDeclarations(s, scope)
	}
	return nil
}

// typeDeclarations lists a type, with the form of its definition in Ref,
// and the fields of its structs.
func typeDeclarations(spec *ast.TypeSpec, scope string) []analyze.Declaration {
	form := syntacticForm(spec.Type)
	typ := analyze.Declaration{Scope: scope, Name: spec.Name.Name, Kind: analyze.DeclType, Ref: string(form)}
	return append([]analyze.Declaration{typ}, fieldDeclarations(spec, scope)...)
}

// valueDeclarations lists the consts or vars of a spec. The blank identifier
// names nothing.
func valueDeclarations(spec *ast.ValueSpec, scope string) []analyze.Declaration {
	var out []analyze.Declaration
	for _, name := range nonBlank(spec.Names) {
		out = append(out, analyze.Declaration{Scope: scope, Name: name.Name, Kind: analyze.DeclConstant})
	}
	return out
}

// nonBlank drops the blank identifier from names.
func nonBlank(names []*ast.Ident) []*ast.Ident {
	out := make([]*ast.Ident, 0, len(names))
	for _, name := range names {
		if !isBlank(name) {
			out = append(out, name)
		}
	}
	return out
}
