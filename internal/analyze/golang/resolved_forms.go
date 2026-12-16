package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// maxTypeHops bounds how many type names typeForms follows, so that a cycle
// of invalid declarations cannot loop.
const maxTypeHops = 8

// typeForms tells the form of a type expression of the file. It follows a
// type the file declares to its definition, and reads the form of a type of
// another file from the project table.
type typeForms struct {
	names *names
	hops  int
}

// of returns the form of the type expression expr.
func (f typeForms) of(expr ast.Expr) typeForm {
	switch t := expr.(type) {
	case *ast.Ident:
		return f.named(t)
	case *ast.SelectorExpr:
		return f.qualified(t)
	case *ast.ParenExpr:
		return f.of(t.X)
	case *ast.IndexExpr:
		return f.of(t.X)
	case *ast.IndexListExpr:
		return f.of(t.X)
	}
	return syntacticForm(expr)
}

// named returns the form of a type name: a type of the file, of the
// package or of a dot import, or a predeclared type.
func (f typeForms) named(id *ast.Ident) typeForm {
	if id.Obj != nil {
		return f.declaredInFile(id)
	}
	if sym := f.names.ident(id); sym.kind == symType {
		return tableForm(f.names.table, sym.projectKey(id.Name))
	}
	return predeclaredForms[id.Name]
}

// declaredInFile follows a type name the file declares to its definition. A
// type parameter has no form, and neither has a name met once the run ended.
func (f typeForms) declaredInFile(id *ast.Ident) typeForm {
	spec, ok := id.Obj.Decl.(*ast.TypeSpec)
	if !ok || f.hops >= maxTypeHops || f.names.stopped() {
		return formUnknown
	}
	return typeForms{names: f.names, hops: f.hops + 1}.of(spec.Type)
}

// qualified returns the form of `pkg.Type`. A type outside the project has
// no form.
func (f typeForms) qualified(sel *ast.SelectorExpr) typeForm {
	sym, ok := f.names.qualified(sel)
	if !ok || sym.kind != symType {
		return formUnknown
	}
	return tableForm(f.names.table, sym.projectKey(sel.Sel.Name))
}

// tableForm returns the form the project table records for a type. Two
// declarations of the type that disagree give no form.
func tableForm(t *analyze.Table, key analyze.UnitKey) typeForm {
	form, seen := formUnknown, false
	for _, d := range t.Lookup(key.Scope, key.Name) {
		if d.Kind != analyze.DeclType {
			continue
		}
		if seen && typeForm(d.Ref) != form {
			return formUnknown
		}
		form, seen = typeForm(d.Ref), true
	}
	return form
}
