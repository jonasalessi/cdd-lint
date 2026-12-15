package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// logicalOperators counts each `&&` and each `||` once, at the operator, so
// `a && b` is 1 and `a && b || c` is 2. `!` and the bitwise operators never
// count.
type logicalOperators struct {
	rec *recorder
}

// visit counts n when it is a logical operator.
func (l *logicalOperators) visit(n ast.Node, _ ancestry) {
	bin, ok := n.(*ast.BinaryExpr)
	if !ok || (bin.Op != token.LAND && bin.Op != token.LOR) {
		return
	}
	l.rec.add(l.rec.occurrence(config.ItemLogicalOperator, bin.OpPos, bin.OpPos+token.Pos(len(bin.Op.String()))))
	l.rec.sight(config.ConstructLogicalOperator, bin.OpPos)
}
