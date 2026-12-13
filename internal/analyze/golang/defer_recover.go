package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// recoverName is the predeclared function that stops a panic.
const recoverName = "recover"

// errorHandling sights each `defer` and each call of the predeclared
// recover. No Go item counts them; the uncovered list shows them until the
// team decides.
type errorHandling struct {
	rec *recorder
}

// visit sights n when it is a defer or a recover call.
func (e *errorHandling) visit(n ast.Node, _ ancestry) {
	switch n := n.(type) {
	case *ast.DeferStmt:
		e.rec.sight(config.ConstructDeferRecover, n.Pos())
	case *ast.CallExpr:
		if isPredeclaredRecover(n.Fun) {
			e.rec.sight(config.ConstructDeferRecover, n.Pos())
		}
	}
}

// isPredeclaredRecover reports whether fun is recover, not shadowed in the
// file.
func isPredeclaredRecover(fun ast.Expr) bool {
	id, ok := fun.(*ast.Ident)
	return ok && id.Name == recoverName && id.Obj == nil
}
