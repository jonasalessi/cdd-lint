package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// logicalAssignmentQuestion is the doubt `&&=` and `||=` raise.
const logicalAssignmentQuestion = "Is &&= or ||= a logical operator? No item says, so it is not counted."

// operators counts the logical operators and the optional chaining of a
// statement.
type operators struct {
	ledger *ledger
}

// logicalOperator counts one `&&` or `||` token.
func (o *operators) logicalOperator(n *ts.Node) {
	o.ledger.count(config.ItemLogicalOperator, config.ConstructLogicalOperator, n)
}

// nullish counts one `??` or `??=` token under optional chaining.
func (o *operators) nullish(n *ts.Node) {
	o.ledger.count(config.ItemOptionalChaining, config.ConstructNullish, n)
}

// optionalChain counts one `?.` token, in a member access, a subscript or a
// call.
func (o *operators) optionalChain(n *ts.Node) {
	o.ledger.count(config.ItemOptionalChaining, config.ConstructOptionalChain, n)
}

// logicalAssignment raises a doubt for `&&=` and `||=` and counts nothing.
func (o *operators) logicalAssignment(n *ts.Node) {
	o.ledger.doubt(config.ConstructLogicalAssignment, logicalAssignmentQuestion, treesitter.SpanOf(n))
}
