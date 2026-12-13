package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// typeName records a type in any type position: a property, parameter,
// return, receiver, supertype, `is`, `as`, generic argument, function type,
// `catch` or annotation. Its identifiers are the segments of a qualified
// name such as `com.acme.Money` or `Outer.Inner`.
func typeName(c *collector, n *ts.Node) {
	if ref, ok := c.typeRef(n); ok {
		c.Seg.Refs = append(c.Seg.Refs, ref)
	}
}

// typeRef returns the reference a user type makes, false when it names
// nothing.
func (c *collector) typeRef(n *ts.Node) (jvm.Ref, bool) {
	if n == nil {
		return jvm.Ref{}, false
	}
	var names []string
	for _, child := range treesitter.NamedChildren(n) {
		part := child
		if c.g.kindOf(&part) == kindIdentifier {
			names = append(names, c.Text(&part))
		}
	}
	return jvm.Ref{Segments: names, Form: jvm.FormType, At: treesitter.SpanOf(n)}, len(names) > 0
}

// navigation counts a safe call and records a member access on a name, such
// as `Plan.GOLD`, `Money::of` or an inline `com.acme.Plan.GOLD`, with every
// segment of the dotted name.
func navigation(c *collector, n *ts.Node) {
	safeCall(c, n)
	head := treesitter.FirstNamedChild(n)
	if c.g.kindOf(head) != kindIdentifier {
		return
	}
	names, last := c.accessChain(n, []string{c.Text(head)})
	c.Ref(names, jvm.FormExpression, spanFrom(head, last))
}

// accessChain appends the member names of the chain of plain `.` accesses
// that starts at n and returns them with the outermost access. A `?.` or a
// `::` ends the dotted name.
func (c *collector) accessChain(n *ts.Node, names []string) ([]string, *ts.Node) {
	for c.isPlainAccess(n) {
		names = append(names, c.Text(memberOf(n)))
		outer := n.Parent()
		if c.g.kindOf(outer) != kindNavigationExpression || treesitter.FirstNamedChild(outer).Id() != n.Id() {
			return names, n
		}
		n = outer
	}
	return names, n
}

// isPlainAccess reports whether a navigation is a plain `.` access.
func (c *collector) isPlainAccess(n *ts.Node) bool {
	return !hasToken(n, c.g.tokens.safeCall) && !hasToken(n, c.g.tokens.memberRef)
}

// memberOf returns the member a navigation ends with.
func memberOf(n *ts.Node) *ts.Node {
	if n == nil || n.NamedChildCount() < 2 {
		return nil
	}
	return n.NamedChild(n.NamedChildCount() - 1)
}

// spanFrom is the range from the start of first to the end of last.
func spanFrom(first, last *ts.Node) treesitter.Span {
	start, end := treesitter.SpanOf(first), treesitter.SpanOf(last)
	return treesitter.Span{Line: start.Line, Col: start.Col, EndLine: end.EndLine, EndCol: end.EndCol}
}
