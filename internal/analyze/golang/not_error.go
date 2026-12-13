package golang

import (
	"go/ast"
	"go/token"
	"slices"
)

// The predeclared functions whose result is never an error.
const (
	newName  = "new"
	makeName = "make"
)

// provenNotError reports whether the declaration of id proves that it is not
// an error: an explicit type that is not an interface, or a value whose type
// cannot be error.
func provenNotError(id *ast.Ident, forms typeForms) bool {
	b := declaredBinding(id)
	if b.declaredType != nil {
		return isConcrete(forms.of(b.declaredType))
	}
	return b.value != nil && isNotErrorValue(b.value)
}

// isNotErrorValue reports whether a value cannot have the type error: a
// composite literal or its address, a func or basic literal, or a call of
// recover, new or make.
func isNotErrorValue(v ast.Expr) bool {
	switch e := v.(type) {
	case *ast.CompositeLit, *ast.FuncLit, *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		_, isLiteral := e.X.(*ast.CompositeLit)
		return e.Op == token.AND && isLiteral
	case *ast.CallExpr:
		return isPredeclaredCall(e.Fun, recoverName, newName, makeName)
	}
	return false
}

// isPredeclaredCall reports whether fun is one of the predeclared functions
// named, not shadowed in the file.
func isPredeclaredCall(fun ast.Expr, names ...string) bool {
	id, ok := fun.(*ast.Ident)
	return ok && id.Obj == nil && slices.Contains(names, id.Name)
}
