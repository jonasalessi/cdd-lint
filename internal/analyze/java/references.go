package java

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// inferredType is the `var` of a local declaration, which the grammar
// spells as a type name but names no type.
const inferredType = "var"

// typeName records a simple type name in any type position: a field,
// parameter, return, local, cast, `new`, generic argument, `catch`,
// `extends` or `implements`. A segment of a qualified name is read with the
// whole name, and a type parameter's own name declares it.
func typeName(c *collector, n *ts.Node) {
	if c.parts.take(n) {
		return
	}
	if name := c.Text(n); name != inferredType {
		c.Ref([]string{name}, jvm.FormType, treesitter.SpanOf(n))
	}
}

// qualifiedTypeName records a type written with its qualifier, such as
// `Outer.Inner` or an inline `com.acme.Money`, once for the outermost name.
// Its type identifiers are segments, not names of their own.
func qualifiedTypeName(c *collector, n *ts.Node) {
	c.parts.push(c.g, treesitter.NamedChildren(n))
	if !c.qualifiers.Outermost(n, treesitter.FirstNamedChild(n)) {
		return
	}
	if names := c.segments(n); len(names) > 0 {
		c.Ref(names, jvm.FormType, treesitter.SpanOf(n))
	}
}

// segments returns the simple names of a qualified name in order, nil when
// it has more than jvm.MaxChainSegments of them. It reads the name from its
// outermost qualifier in.
func (c *collector) segments(n *ts.Node) []string {
	var names []string
	for c.isQualifiedName(n) && len(names) <= jvm.MaxChainSegments {
		names = c.namesAfterQualifier(names, n)
		n = treesitter.FirstNamedChild(n)
	}
	if c.isSimpleName(n) {
		names = append(names, c.Text(n))
	}
	if len(names) > jvm.MaxChainSegments {
		return nil
	}
	slices.Reverse(names)
	return names
}

// namesAfterQualifier appends the simple names that follow the qualifier of
// the qualified name n to names, last first.
func (c *collector) namesAfterQualifier(names []string, n *ts.Node) []string {
	children := treesitter.NamedChildren(n)
	for i := len(children) - 1; i > 0; i-- {
		if part := &children[i]; c.isSimpleName(part) {
			names = append(names, c.Text(part))
		}
	}
	return names
}

// isQualifiedName reports whether n is a name with a qualifier.
func (c *collector) isQualifiedName(n *ts.Node) bool {
	k := c.g.kindOf(n)
	return k == kindScopedTypeIdentifier || k == kindScopedIdentifier
}

// isSimpleName reports whether n is a name without a qualifier.
func (c *collector) isSimpleName(n *ts.Node) bool {
	k := c.g.kindOf(n)
	return k == kindTypeIdentifier || k == kindIdentifier
}

// memberAccess records a member access on a name, such as `Plan.GOLD` or an
// inline `com.acme.Plan.GOLD`, with every segment of the dotted name. The
// outermost access of a chain reads it; the accesses inside add nothing.
func memberAccess(c *collector, n *ts.Node) {
	if !c.chain.Outermost(n, n.ChildByFieldId(c.g.fields.object)) {
		return
	}
	if names, head := c.accessChain(n); head != nil {
		c.Ref(names, jvm.FormExpression, spanFrom(head, n))
	}
}

// accessChain returns the segments of the dotted name that the chain of
// accesses ending at outer spells, with the name it starts at. The head is
// nil when the chain does not start at a name or has more than
// jvm.MaxChainSegments segments.
func (c *collector) accessChain(outer *ts.Node) ([]string, *ts.Node) {
	var names []string
	n := outer
	for c.g.kindOf(n) == kindFieldAccess && len(names) < jvm.MaxChainSegments {
		names = append(names, c.Text(n.ChildByFieldId(c.g.fields.field)))
		n = n.ChildByFieldId(c.g.fields.object)
	}
	if c.g.kindOf(n) != kindIdentifier || len(names) == jvm.MaxChainSegments {
		return nil, nil
	}
	names = append(names, c.Text(n))
	slices.Reverse(names)
	return names, n
}

// methodReferenceQualifier records the name before `::` when it is a plain
// name, which may be a type (`Money::of`) or a variable.
func methodReferenceQualifier(c *collector, n *ts.Node) {
	if first := treesitter.FirstNamedChild(n); c.g.kindOf(first) == kindIdentifier {
		c.Ref([]string{c.Text(first)}, jvm.FormExpression, treesitter.SpanOf(first))
	}
}

// annotationName records the type an annotation names.
func annotationName(c *collector, n *ts.Node) {
	if name := n.ChildByFieldId(c.g.fields.name); name != nil {
		c.Ref(c.segments(name), jvm.FormType, treesitter.SpanOf(name))
	}
}

// spanFrom is the range from the start of first to the end of last.
func spanFrom(first, last *ts.Node) treesitter.Span {
	start, end := treesitter.SpanOf(first), treesitter.SpanOf(last)
	return treesitter.Span{Line: start.Line, Col: start.Col, EndLine: end.EndLine, EndCol: end.EndCol}
}
