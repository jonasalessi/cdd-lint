package golang

import (
	"go/ast"
	"slices"
)

// binding is what the declaration of a name says about it: the type it is
// declared with and the value it is bound to, each nil when absent.
type binding struct {
	declaredType ast.Expr
	value        ast.Expr
}

// declaredBinding reads the declaration of id in the file: a parameter or a
// result, a var or a const, or a `:=`.
func declaredBinding(id *ast.Ident) binding {
	if id.Obj == nil {
		return binding{}
	}
	switch d := id.Obj.Decl.(type) {
	case *ast.Field:
		return binding{declaredType: d.Type}
	case *ast.ValueSpec:
		return binding{declaredType: d.Type, value: pairedValue(d.Names, d.Values, id.Name)}
	case *ast.AssignStmt:
		return binding{value: pairedValue(identsOf(d.Lhs), d.Rhs, id.Name)}
	}
	return binding{}
}

// pairedValue returns the value that a declaration with one value per name
// binds to name. A call that returns several values pairs nothing.
func pairedValue(names []*ast.Ident, values []ast.Expr, name string) ast.Expr {
	i := slices.IndexFunc(names, func(n *ast.Ident) bool { return n.Name == name })
	if i < 0 || len(names) != len(values) {
		return nil
	}
	return values[i]
}
