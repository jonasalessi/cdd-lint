package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// superclass sights a class `extends` and keeps its type, which Resolve
// counts as inheritance when it is a project class. Interfaces extend
// through extends_interfaces, so this clause always names a class.
func superclass(c *collector, n *ts.Node) {
	parent := treesitter.FirstNamedChild(n)
	if parent == nil {
		return
	}
	c.Sight(config.ConstructExtendsClass, parent)
	if names := c.segments(typeNameOf(c.g, parent), nil); len(names) > 0 {
		c.Seg.Supers = append(c.Seg.Supers, jvm.Ref{Segments: names, Form: jvm.FormType, At: treesitter.SpanOf(parent)})
	}
}

// typeNameOf returns the name of a type, without its generic arguments.
func typeNameOf(g *grammar, n *ts.Node) *ts.Node {
	if g.kindOf(n) == kindGenericType {
		return treesitter.FirstNamedChild(n)
	}
	return n
}

// implementsList sights each interface a class, enum or record implements.
func implementsList(c *collector, n *ts.Node) {
	c.sightListed(config.ConstructImplements, n)
}

// interfaceExtendsList sights each interface an interface extends.
func interfaceExtendsList(c *collector, n *ts.Node) {
	c.sightListed(config.ConstructInterfaceExtends, n)
}

// sightListed sights construct once per type of the clause's type list.
func (c *collector) sightListed(construct config.ConstructID, n *ts.Node) {
	list := c.g.childOfKind(n, kindTypeList)
	if list == nil {
		return
	}
	for _, child := range treesitter.NamedChildren(list) {
		listed := child
		c.Sight(construct, &listed)
	}
}

// anonymousClass sights an object creation that brings a class body: an
// anonymous class, which is never inheritance.
func anonymousClass(c *collector, n *ts.Node) {
	if c.g.childOfKind(n, kindClassBody) != nil {
		c.Sight(config.ConstructAnonymousClass, nodeOr(n.ChildByFieldId(c.g.fields.kindType), n))
	}
}
