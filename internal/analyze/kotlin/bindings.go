package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// localType binds the name of a class, object or companion the segment
// declares, nested or local included, so a reference to it is a reference
// to the unit itself, and keeps the names of its classes.
func localType(c *collector, n *ts.Node) {
	name := n.ChildByFieldId(c.g.fields.name)
	if name == nil {
		return
	}
	c.Seg.Local.Add(c.Text(name))
	if unit, _ := typeOf(c.g, n); unit == unitClass {
		c.Seg.Classes.Add(c.Text(name))
	}
}

// typeParameter binds a type parameter, which names no project type.
func typeParameter(c *collector, n *ts.Node) {
	if name := c.g.childOfKind(n, kindIdentifier); name != nil {
		c.Seg.Local.Add(c.Text(name))
	}
}

// boundVariable binds the name a variable declaration or a parameter
// introduces.
func boundVariable(c *collector, n *ts.Node) {
	if name := c.g.childOfKind(n, kindIdentifier); name != nil {
		c.Seg.Bound.Add(c.Text(name))
	}
}

// classParameter binds a constructor parameter, and counts it as a local
// variable when `val` or `var` makes it a property.
func classParameter(c *collector, n *ts.Node) {
	boundVariable(c, n)
	if hasToken(n, c.g.tokens.val) || hasToken(n, c.g.tokens.variable) {
		c.Add(config.ItemLocalVariable, n)
	}
}

// property counts one property declaration as a local variable, wherever
// it sits, `val (a, b) = p` included. An interface property with no value
// of its own describes a shape and does not count.
func property(c *collector, n *ts.Node) {
	if !isShape(c.g, n, c.up.Up(1), c.up.Up(2)) {
		c.Add(config.ItemLocalVariable, n)
	}
}

// isShape reports whether a property, whose parent is body and whose
// grandparent is owner, is an interface member with no initializer, no
// delegate and no accessor body.
func isShape(g *grammar, n *ts.Node, body, owner *frame) bool {
	if kindAt(body) != kindClassBody || !isInterface(g, nodeOf(owner)) {
		return false
	}
	return !hasToken(n, g.tokens.assign) && !hasValue(g, n)
}

// hasValue reports whether a property is delegated or has an accessor with
// a body.
func hasValue(g *grammar, n *ts.Node) bool {
	for _, child := range treesitter.NamedChildren(n) {
		c := child
		switch g.kindOf(&c) {
		case kindPropertyDelegate:
			return true
		case kindGetter, kindSetter:
			if g.childOfKind(&c, kindFunctionBody) != nil {
				return true
			}
		}
	}
	return false
}
