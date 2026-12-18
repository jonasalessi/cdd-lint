package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ifStatement counts an `if`, or an `else if` when it is the alternative of
// another `if`, and its final `else`. Each sits on its keyword, so if-else
// is 2 and if / else if / else is 3.
func ifStatement(c *collector, n *ts.Node) {
	construct := config.ConstructIf
	if isElseIf(c.g, n, c.up.Up(1)) {
		construct = config.ConstructElseIf
	}
	c.Count(config.ItemConditionalBranch, construct, n.Child(0))
	alternative := n.ChildByFieldId(c.g.fields.alternative)
	if alternative != nil && c.g.kindOf(alternative) != kindIfStatement {
		c.Count(
			config.ItemConditionalBranch,
			config.ConstructElse,
			nodeOr(treesitter.ChildBefore(n, alternative), alternative),
		)
	}
}

// isElseIf reports whether the `if` n is the alternative of its parent.
func isElseIf(g *grammar, n *ts.Node, parent *frame) bool {
	if kindAt(parent) != kindIfStatement {
		return false
	}
	alternative := parent.node.ChildByFieldId(g.fields.alternative)
	return alternative != nil && alternative.Id() == n.Id()
}

// switchLabel counts one `case` keyword or one `default`, in a statement or
// an expression, arrow form or not: `case A, B ->` is one label, `case A:
// case B:` two. A label that names nothing is `default`; `case null,
// default` has one `case` keyword and is a case.
func switchLabel(c *collector, n *ts.Node) {
	construct := config.ConstructDefault
	if hasCode(c.g, n) {
		construct = config.ConstructCase
	}
	c.Count(config.ItemSwitchCase, construct, n)
}

// hasCode reports whether n has a named child that is not a comment.
func hasCode(g *grammar, n *ts.Node) bool {
	for child := range treesitter.Children(n) {
		if child.IsNamed() && !g.isComment(child) {
			return true
		}
	}
	return false
}

// caseGuard sights the `when` guard of a pattern case, which no Java
// template item describes.
func caseGuard(c *collector, n *ts.Node) {
	c.Sight(config.ConstructCaseGuard, n)
}

// ternary counts one conditional expression per operator.
func ternary(c *collector, n *ts.Node) {
	c.Count(config.ItemConditionalExpression, config.ConstructTernary, n)
}
