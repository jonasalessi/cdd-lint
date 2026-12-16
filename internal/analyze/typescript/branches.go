package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// branches counts the conditional branches, switch labels, conditional
// operators and exception handlers of a statement.
type branches struct {
	g      *grammar
	place  *place
	ledger *ledger
}

// ifStatement counts an `if`, or the `if` of an `else if`.
func (b *branches) ifStatement(n *ts.Node) {
	construct := config.ConstructIf
	if b.place.parent().kind == kindElseClause {
		construct = config.ConstructElseIf
	}
	b.ledger.count(config.ItemConditionalBranch, construct, keyword(n))
}

// elseClause counts a final `else`. The `else` of an `else if` adds
// nothing: its `if` counts, so if / else if / else is 3.
func (b *branches) elseClause(n *ts.Node) {
	if b.g.kindOf(treesitter.FirstNamedChild(n)) == kindIfStatement {
		return
	}
	b.ledger.count(config.ItemConditionalBranch, config.ConstructElse, keyword(n))
}

// switchCase counts one `case` label; stacked labels count 1 each.
func (b *branches) switchCase(n *ts.Node) {
	b.ledger.count(config.ItemSwitchCase, config.ConstructCase, keyword(n))
}

// switchDefault counts the `default` of a switch.
func (b *branches) switchDefault(n *ts.Node) {
	b.ledger.count(config.ItemSwitchCase, config.ConstructDefault, keyword(n))
}

// ternary counts one conditional operator.
func (b *branches) ternary(n *ts.Node) {
	b.ledger.count(config.ItemConditionalExpression, config.ConstructTernary, n)
}

// tryStatement counts the `try` block.
func (b *branches) tryStatement(n *ts.Node) {
	b.ledger.count(config.ItemExceptionHandling, config.ConstructTry, keyword(n))
}

// catchClause counts a `catch` block.
func (b *branches) catchClause(n *ts.Node) {
	b.ledger.count(config.ItemExceptionHandling, config.ConstructCatch, keyword(n))
}

// finallyClause counts a `finally` block.
func (b *branches) finallyClause(n *ts.Node) {
	b.ledger.count(config.ItemExceptionHandling, config.ConstructFinally, keyword(n))
}

// throwStatement is seen but never counted.
func (b *branches) throwStatement(n *ts.Node) {
	b.ledger.sight(config.ConstructThrow, treesitter.SpanOf(keyword(n)))
}
