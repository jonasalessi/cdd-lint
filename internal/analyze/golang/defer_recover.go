package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// recoverName is the predeclared function that stops a panic.
const recoverName = "recover"

// errorHandling sights each `defer` and each call of the predeclared
// recover. No Go item counts them. The rule of function_argument names the
// target of a defer, so it covers defer; nothing covers recover, so the
// uncovered list shows it until the team decides.
type errorHandling struct {
	rec *recorder
}

// visit sights n when it is a defer or a recover call.
func (e *errorHandling) visit(n ast.Node, _ ancestry) {
	switch n := n.(type) {
	case *ast.DeferStmt:
		e.rec.sight(config.ConstructDefer, n.Pos())
	case *ast.CallExpr:
		if isPredeclaredCall(n.Fun, recoverName) {
			e.rec.sight(config.ConstructRecover, n.Pos())
		}
	}
}
