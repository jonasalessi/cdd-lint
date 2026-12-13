package golang

import (
	"go/ast"
	"strings"
)

// The names that mark an error by convention: err itself and any name that
// ends in Err, such as closeErr; and the predeclared error type.
const (
	errName   = "err"
	errSuffix = "Err"
	errorType = "error"
)

// isErrorName reports whether the syntax proves that id is an error.
func isErrorName(id *ast.Ident) bool {
	if id.Name == errName || strings.HasSuffix(id.Name, errSuffix) {
		return true
	}
	if id.Obj == nil {
		return false
	}
	return declaredAsError(id.Obj.Decl) || boundToLastResult(id, id.Obj.Decl)
}

// declaredAsError reports whether a parameter, a result or a var is
// declared with the type `error`.
func declaredAsError(decl any) bool {
	switch d := decl.(type) {
	case *ast.Field:
		return isErrorType(d.Type)
	case *ast.ValueSpec:
		return isErrorType(d.Type)
	}
	return false
}

// isErrorType reports whether a type expression is the predeclared error.
func isErrorType(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == errorType && id.Obj == nil
}

// boundToLastResult reports whether id is the last of several names that
// one call assigns, which is where Go returns its error.
func boundToLastResult(id *ast.Ident, decl any) bool {
	assign, ok := decl.(*ast.AssignStmt)
	if !ok || len(assign.Lhs) < 2 || len(assign.Rhs) != 1 {
		return false
	}
	_, isCall := assign.Rhs[0].(*ast.CallExpr)
	last, isIdent := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident)
	return isCall && isIdent && last.Name == id.Name
}
