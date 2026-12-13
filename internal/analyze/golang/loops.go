package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loops counts each `for`, in every form and over a `range`, as one loop,
// and each loop inside another loop of the same function as one
// nested_loop. A loop in a func literal inside a loop is not nested, since
// the literal is a function of its own, but it is a doubt.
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

// countNested counts n once more when a loop of its function holds it, and
// doubts it when a loop holds the func literal it runs in.
func (l *loops) countNested(n ast.Node, up ancestry) {
	switch {
	case up.loopsAbove() > 0:
		l.rec.count(config.ItemNestedLoop, n)
		l.rec.sight(config.ConstructNestedLoop, n.Pos())
	case up.loopAroundLiteral():
		l.rec.doubt(loopInLiteralDoubt(), n.Pos())
	}
}

// loopInLiteralDoubt asks the team about a loop in a func literal that a
// loop encloses. It counts as no nested_loop now, and would be one.
func loopInLiteralDoubt() analyze.Doubt {
	return analyze.Doubt{
		Construct: config.ConstructNestedLoop,
		Question: "is this loop nested? A loop encloses the func literal the loop runs in, " +
			"but a func literal is a function of its own, so the loop is not counted as a nested_loop",
		Instead: config.ItemNestedLoop,
	}
}
