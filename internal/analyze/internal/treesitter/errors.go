package treesitter

import (
	"strconv"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// SyntaxError opens the warning a file that does not parse produces; the
// position of the first error follows it.
const SyntaxError = "syntax error"

// FirstErrorNode returns the first ERROR or MISSING node in n's subtree in
// document order, nil when the subtree is clean. A grammar can miss a token
// it keeps hidden, such as an automatic semicolon, which has no node of its
// own: the innermost node that holds it stands in for it.
func FirstErrorNode(n *ts.Node) *ts.Node {
	if !n.HasError() {
		return nil
	}
	if n.IsError() || n.IsMissing() {
		return n
	}
	if c := firstChildWithError(n); c != nil {
		return FirstErrorNode(c)
	}
	return n
}

func firstChildWithError(n *ts.Node) *ts.Node {
	for c := range Children(n) {
		if c.HasError() {
			return c
		}
	}
	return nil
}

// SyntaxWarning names the position of the first error or missing node,
// 1-based, falling back to 1:1 when the tree is clean. The path stays out
// of it: every caller already attaches the warning to the file it came
// from.
func SyntaxWarning(root *ts.Node) string {
	line, col := 1, 1
	if n := FirstErrorNode(root); n != nil {
		line, col = Position(n)
	}
	return SyntaxError + " at " + strconv.Itoa(line) + ":" + strconv.Itoa(col)
}
