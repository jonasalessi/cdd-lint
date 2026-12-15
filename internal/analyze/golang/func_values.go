package golang

import "go/ast"

// holdsFunction reports whether the declaration of id proves that it holds a
// function: a parameter, a result or a var declared with a func type, named
// or not, or a name bound to a func literal.
func holdsFunction(id *ast.Ident, forms typeForms) bool {
	b := declaredBinding(id)
	if b.declaredType != nil {
		return forms.of(b.declaredType) == formFunc
	}
	_, isLiteral := b.value.(*ast.FuncLit)
	return isLiteral
}
