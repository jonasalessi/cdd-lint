package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ifExpression counts an `if`, used as a statement or as an expression, or
// an `else if` when it is the branch after another `if`'s `else`, and the
// final `else`. Each sits on its keyword, so if-else is 2.
func ifExpression(c *collector, n *ts.Node) {
	construct := config.ConstructIf
	if isElseIf(c.g, n) {
		construct = config.ConstructElseIf
	}
	c.Count(config.ItemConditionalBranch, construct, n.Child(0))
	if alternative := alternativeOf(c.g, n); alternative != nil && c.g.kindOf(alternative) != kindIfExpression {
		c.Count(config.ItemConditionalBranch, config.ConstructElse, nodeOr(alternative.PrevSibling(), alternative))
	}
}

// alternativeOf returns the branch after `else`. The grammar has no field
// for either branch: an `if` with an `else` holds two branches beside its
// condition.
func alternativeOf(g *grammar, n *ts.Node) *ts.Node {
	branches := g.code(n)
	if len(branches) < 3 {
		return nil
	}
	return &branches[len(branches)-1]
}

// isElseIf reports whether the `if` n is the alternative of its parent.
func isElseIf(g *grammar, n *ts.Node) bool {
	parent := n.Parent()
	if g.kindOf(parent) != kindIfExpression {
		return false
	}
	alternative := alternativeOf(g, parent)
	return alternative != nil && alternative.Id() == n.Id()
}

// whenEntry counts one `when` arm, the `else` arm included, however many
// values its condition lists.
func whenEntry(c *collector, n *ts.Node) {
	construct := config.ConstructDefault
	if n.ChildByFieldId(c.g.fields.condition) != nil {
		construct = config.ConstructCase
	}
	c.Count(config.ItemSwitchCase, construct, n.Child(0))
}

// nodeOr returns n when the grammar gave one and fallback otherwise.
func nodeOr(n, fallback *ts.Node) *ts.Node {
	if n == nil {
		return fallback
	}
	return n
}
