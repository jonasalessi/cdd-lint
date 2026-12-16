package kotlin

import (
	"slices"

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
// segment of the dotted name. The outermost access of a chain reads it; the
// accesses inside add nothing more than their safe calls.
func navigation(c *collector, n *ts.Node) {
	safeCall(c, n)
	if !c.chain.Outermost(n, treesitter.FirstNamedChild(n)) {
		return
	}
	if name, ok := c.accessChain(n); ok {
		c.Ref(name.segments, jvm.FormExpression, spanFrom(name.head, name.end))
	}
}

// dottedName is the plain dotted name a chain of accesses starts with: its
// segments, the name it starts at and the access it ends at.
type dottedName struct {
	segments  []string
	head, end *ts.Node
}

// accessChain returns the dotted name the chain of accesses ending at outer
// starts with, false when the chain does not start at a name or has more
// than jvm.MaxChainSegments segments.
func (c *collector) accessChain(outer *ts.Node) (dottedName, bool) {
	name := dottedName{end: outer}
	n, accesses := outer, 0
	for ; c.g.kindOf(n) == kindNavigationExpression && accesses < jvm.MaxChainSegments; accesses++ {
		c.readAccess(&name, n)
		n = treesitter.FirstNamedChild(n)
	}
	if c.g.kindOf(n) != kindIdentifier || accesses == jvm.MaxChainSegments {
		return dottedName{}, false
	}
	name.segments = append(name.segments, c.Text(n))
	slices.Reverse(name.segments)
	name.head = n
	return name, true
}

// readAccess adds the member of a plain `.` access to name, which is read
// from the outermost access in. A `?.` or a `::` ends the dotted name, so it
// drops what the accesses around it added.
func (c *collector) readAccess(name *dottedName, n *ts.Node) {
	if c.isPlainAccess(n) {
		name.segments = append(name.segments, c.Text(memberOf(n)))
		return
	}
	name.segments, name.end = name.segments[:0], n
}

// isPlainAccess reports whether a navigation is a plain `.` access.
func (c *collector) isPlainAccess(n *ts.Node) bool {
	return !hasToken(n, c.g.tokens.safeCall) && !hasToken(n, c.g.tokens.memberRef)
}

// memberOf returns the member a navigation ends with.
func memberOf(n *ts.Node) *ts.Node {
	return n.NamedChild(n.NamedChildCount() - 1)
}

// spanFrom is the range from the start of first to the end of last.
func spanFrom(first, last *ts.Node) treesitter.Span {
	start, end := treesitter.SpanOf(first), treesitter.SpanOf(last)
	return treesitter.Span{Line: start.Line, Col: start.Col, EndLine: end.EndLine, EndCol: end.EndCol}
}
