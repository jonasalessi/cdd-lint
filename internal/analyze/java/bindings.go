package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// localType binds the name of a type the segment declares, nested or local
// included, so a reference to it is a reference to the unit itself.
func localType(c *collector, n *ts.Node) {
	if name := n.ChildByFieldId(c.g.fields.name); name != nil {
		c.Seg.Local.Add(c.Text(name))
	}
}

// typeParameter binds a type parameter, which names no project type, so its
// own name is no reference.
func typeParameter(c *collector, n *ts.Node) {
	if name := treesitter.FirstNamedChild(n); name != nil {
		c.Seg.Local.Add(c.Text(name))
		c.parts.push(c.g, []ts.Node{*name})
	}
}

// boundName binds the name field of n: a catch parameter or the binding of
// an instanceof pattern.
func boundName(c *collector, n *ts.Node) {
	if name := n.ChildByFieldId(c.g.fields.name); name != nil {
		c.Seg.Bound.Add(c.Text(name))
	}
}

// lambdaParameters binds the parameters of a lambda written without types;
// typed ones are formal parameters.
func lambdaParameters(c *collector, n *ts.Node) {
	params := n.ChildByFieldId(c.g.fields.parameters)
	switch c.g.kindOf(params) {
	case kindIdentifier:
		c.Seg.Bound.Add(c.Text(params))
	case kindInferredParameters:
		for _, child := range treesitter.NamedChildren(params) {
			name := child
			c.Seg.Bound.Add(c.Text(&name))
		}
	}
}

// patternBinding binds the variable of a type pattern, `Foo f`.
func patternBinding(c *collector, n *ts.Node) {
	if name := c.g.childOfKind(n, kindIdentifier); name != nil {
		c.Seg.Bound.Add(c.Text(name))
	}
}
