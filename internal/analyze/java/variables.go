package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// variableDeclarator counts one declared variable -- a local, a field or an
// interface constant -- and binds its name. `int a, b;` is two.
func variableDeclarator(c *collector, n *ts.Node) {
	boundName(c, n)
	switch c.g.kindOf(n.Parent()) {
	case kindLocalVariableDeclaration, kindFieldDeclaration, kindConstantDeclaration:
		c.Add(config.ItemLocalVariable, n)
	}
}

// resource counts a try-with-resources resource that declares a name; one
// that names an existing variable declares nothing.
func resource(c *collector, n *ts.Node) {
	if n.ChildByFieldId(c.g.fields.name) != nil {
		boundName(c, n)
		c.Add(config.ItemLocalVariable, n)
	}
}

// formalParameter binds a parameter, and counts a record component, which
// is a field with a shorter spelling. Every other parameter stays 0.
func formalParameter(c *collector, n *ts.Node) {
	boundName(c, n)
	if isRecordComponent(c.g, n) {
		c.Add(config.ItemLocalVariable, n)
	}
}

// isRecordComponent reports whether a formal parameter belongs to the
// component list of a record.
func isRecordComponent(g *grammar, n *ts.Node) bool {
	list := n.Parent()
	if list == nil {
		return false
	}
	owner := list.Parent()
	if g.kindOf(owner) != kindRecordDeclaration {
		return false
	}
	components := owner.ChildByFieldId(g.fields.parameters)
	return components != nil && components.Id() == list.Id()
}
