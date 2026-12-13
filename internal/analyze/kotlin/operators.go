package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The binary operators that count. `!` and the bitwise infix functions
// never do.
const (
	opAnd   = "&&"
	opOr    = "||"
	opElvis = "?:"
)

// binaryOperator counts one `&&` or `||` as a logical operator, and one
// Elvis `?:` as optional chaining, each on the operator.
func binaryOperator(c *collector, n *ts.Node) {
	op := n.ChildByFieldId(c.g.fields.operator)
	if op == nil {
		return
	}
	switch op.Kind() {
	case opAnd, opOr:
		c.Count(config.ItemLogicalOperator, config.ConstructLogicalOperator, op)
	case opElvis:
		c.Count(config.ItemOptionalChaining, config.ConstructElvis, op)
	}
}

// safeCall counts one `?.` as optional chaining, on the operator.
func safeCall(c *collector, n *ts.Node) {
	if op := tokenChild(n, c.g.tokens.safeCall); op != nil {
		c.Count(config.ItemOptionalChaining, config.ConstructOptionalChain, op)
	}
}
