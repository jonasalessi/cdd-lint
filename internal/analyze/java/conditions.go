package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The short-circuit operators. `!` and the bitwise `&`, `|` and `^` never
// count.
const (
	opAnd = "&&"
	opOr  = "||"
)

// logicalOperator counts one `&&` or `||` on the operator, so `a && b` is 1
// and `a && b || c` is 2.
func logicalOperator(c *collector, n *ts.Node) {
	op := n.ChildByFieldId(c.g.fields.operator)
	if op == nil {
		return
	}
	if kind := op.Kind(); kind == opAnd || kind == opOr {
		c.Count(config.ItemLogicalOperator, config.ConstructLogicalOperator, op)
	}
}
