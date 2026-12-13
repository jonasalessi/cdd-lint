package golang

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// nilName is the predeclared nil an error check compares with.
const nilName = "nil"

// checkShape is how an `if` matches the error_check rule.
type checkShape int

const (
	shapeNone checkShape = iota
	shapeErrorCheck
	shapeUnproven
)

// errorCheck is the outcome of classifying an `if`: its shape and the name
// compared with nil.
type errorCheck struct {
	shape   checkShape
	subject *ast.Ident
}

// classifyErrorCheck matches the error_check rule: an `if` without `else`,
// with no init or a short assignment, whose condition is only a name
// compared with nil by `!=`, and whose body is one `return`. Without types
// the name is an error when its declaration says `error`, when it follows
// the err naming convention, or when it is bound to the last result of a
// call. A name whose declaration proves it is not an error makes a plain
// `if`; any other name is unproven.
func classifyErrorCheck(n *ast.IfStmt, forms typeForms) errorCheck {
	subject := nilComparedName(n.Cond)
	if subject == nil || n.Else != nil || !isShortInit(n.Init) || !isSingleReturn(n.Body) {
		return errorCheck{}
	}
	switch {
	case isErrorName(subject):
		return errorCheck{shape: shapeErrorCheck, subject: subject}
	case provenNotError(subject, forms):
		return errorCheck{}
	}
	return errorCheck{shape: shapeUnproven, subject: subject}
}

// nilComparedName returns the name of `name != nil` or `nil != name`.
func nilComparedName(cond ast.Expr) *ast.Ident {
	cmp, ok := cond.(*ast.BinaryExpr)
	if !ok || cmp.Op != token.NEQ {
		return nil
	}
	x, xok := cmp.X.(*ast.Ident)
	y, yok := cmp.Y.(*ast.Ident)
	switch {
	case xok && yok && isNil(y) && !isNil(x):
		return x
	case xok && yok && isNil(x) && !isNil(y):
		return y
	}
	return nil
}

// isNil reports whether id is the predeclared nil.
func isNil(id *ast.Ident) bool {
	return id.Name == nilName && id.Obj == nil
}

// isShortInit reports whether an `if` init is absent or a short assignment.
func isShortInit(init ast.Stmt) bool {
	if init == nil {
		return true
	}
	assign, ok := init.(*ast.AssignStmt)
	return ok && assign.Tok == token.DEFINE
}

// isSingleReturn reports whether a body is exactly one `return`.
func isSingleReturn(body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}
	_, ok := body.List[0].(*ast.ReturnStmt)
	return ok
}

// unprovenErrorDoubt asks the team about an `if` with the error-check shape
// whose compared name cannot be proven an error. The `if` counts as a
// conditional_branch, and would be an error_check if the name is an error.
func unprovenErrorDoubt(subject *ast.Ident) analyze.Doubt {
	return analyze.Doubt{
		Construct: config.ConstructErrorCheck,
		Question: fmt.Sprintf("is %[1]s an error? The if has the error_check shape, but without types "+
			"%[1]s cannot be proven an error. The if counts as a conditional_branch, "+
			"and would be an error_check if %[1]s is an error", subject.Name),
		Counted: config.ItemConditionalBranch,
		Instead: config.ItemErrorCheck,
	}
}
