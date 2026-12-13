package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loops counts each `for`, in every form and over a `range`, as one loop,
// and each loop inside another loop of the same function as one
// nested_loop. A loop in a func literal inside a loop is not nested: the
// literal is a function of its own.
type loops struct {
	rec *recorder
}

// visit counts n when it is a loop.
func (l *loops) visit(n ast.Node, up ancestry) {
	switch n.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		l.rec.count(config.ItemLoop, n)
		l.rec.sight(config.ConstructLoop, n.Pos())
		l.countNested(n, up)
	}
}

// countNested counts n once more when a loop of its function holds it.
func (l *loops) countNested(n ast.Node, up ancestry) {
	if up.loopsAbove() == 0 {
		return
	}
	l.rec.count(config.ItemNestedLoop, n)
	l.rec.sight(config.ConstructNestedLoop, n.Pos())
}
