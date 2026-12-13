package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// supertype sights one supertype of a named class or object and keeps a
// class supertype, the one written with a constructor call `: Base()`,
// which Resolve counts as inheritance when it is a project class. A class
// whose constructors delegate to super writes a class supertype without the
// call, so its bare supertypes are kept for Resolve to tell apart. The
// supertypes of an anonymous object are never inheritance.
func supertype(c *collector, n *ts.Node) {
	if owner := ownerOf(n); c.g.kindOf(owner) != kindObjectLiteral {
		c.namedSupertype(n, owner)
	}
}

// ownerOf returns the declaration a delegation specifier belongs to.
func ownerOf(n *ts.Node) *ts.Node {
	if list := n.Parent(); list != nil {
		return list.Parent()
	}
	return nil
}

// namedSupertype sights one supertype of the class or object owner.
func (c *collector) namedSupertype(n, owner *ts.Node) {
	child := treesitter.FirstNamedChild(n)
	switch c.g.kindOf(child) {
	case kindConstructorInvocation:
		c.Sight(config.ConstructExtendsClass, child)
		c.keepSuper(c.g.childOfKind(child, kindUserType))
	case kindUserType:
		c.bareSupertype(child, owner)
	case kindExplicitDelegation:
		c.Sight(config.ConstructImplements, child)
	}
}

// bareSupertype sights a supertype written without a constructor call: an
// interface an interface extends, or one an object implements. The bare
// supertype of a class may be a class or an interface, so Resolve sights
// it once the table tells which.
func (c *collector) bareSupertype(n, owner *ts.Node) {
	switch {
	case isInterface(c.g, owner):
		c.Sight(config.ConstructInterfaceExtends, n)
	case c.g.kindOf(owner) == kindClassDeclaration:
		if ref, ok := c.typeRef(n); ok {
			c.Seg.BareSupers = append(c.Seg.BareSupers, ref)
		}
	default:
		c.Sight(config.ConstructImplements, n)
	}
}

// keepSuper keeps the class supertype named by the user type n. The walk
// records the same name as a reference when it reaches n.
func (c *collector) keepSuper(n *ts.Node) {
	if ref, ok := c.typeRef(n); ok {
		c.Seg.Supers = append(c.Seg.Supers, ref)
	}
}

// anonymousObject sights an object expression, which is never
// inheritance.
func anonymousObject(c *collector, n *ts.Node) {
	c.Sight(config.ConstructAnonymousClass, n)
}
