package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// initFunc is the package initializer, which nothing can name.
const initFunc = "init"

// declarationsOf lists the top-level names of a file for the project table:
// each type, each function, each method under "<Type>.<Method>", and each
// package-level const and var. A method name holds a dot, so it never
// collides with an identifier a reference can spell.
func declarationsOf(src *source) []analyze.Declaration {
	var out []analyze.Declaration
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
// `var` declaration. The blank identifier names nothing.
func genDeclarations(gen *ast.GenDecl, scope string) []analyze.Declaration {
	var out []analyze.Declaration
	for _, spec := range gen.Specs {
		for _, name := range specNames(spec) {
			out = append(out, analyze.Declaration{Scope: scope, Name: name.Name, Kind: specKind(gen.Tok)})
		}
	}
	return out
}

// specNames returns the names a type spec or a value spec declares.
func specNames(spec ast.Spec) []*ast.Ident {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return []*ast.Ident{s.Name}
	case *ast.ValueSpec:
		return nonBlank(s.Names)
	}
	return nil
}

// specKind is the table kind of the specs of a `type`, `const` or `var`.
func specKind(tok token.Token) analyze.DeclKind {
	if tok == token.TYPE {
		return analyze.DeclType
	}
	return analyze.DeclConstant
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
