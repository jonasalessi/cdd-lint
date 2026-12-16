package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loop counts one loop on its keyword, plus one nested loop when it is
// written inside another loop of the same method.
func loop(c *collector, n *ts.Node) {
	keyword := n.Child(0)
	c.Count(config.ItemLoop, config.ConstructLoop, keyword)
	c.CountNesting(loopsOf(c.up.Up(1)), keyword)
}

// enhancedFor counts a for-each like any loop, and its binding as a local
// variable.
func enhancedFor(c *collector, n *ts.Node) {
	loop(c, n)
	if binding := n.ChildByFieldId(c.g.fields.name); binding != nil {
		c.Add(config.ItemLocalVariable, binding)
		c.Seg.Bound.Add(c.Text(binding))
	}
}

// loopsInside returns the nesting of a loop written directly inside a node
// of kind k, given outer, the nesting of a loop written beside that node.
// A loop encloses what it holds up to a method or a type body; a lambda on
// the way leaves it unsure whether that code runs once per turn of the
// loop.
func loopsInside(k kind, outer jvm.Nesting) jvm.Nesting {
	switch k {
	case kindForStatement, kindEnhancedForStatement, kindWhileStatement, kindDoStatement:
		return jvm.Nested
	case kindLambdaExpression:
		return outer.InLambda()
	case kindMethodDeclaration, kindConstructorDeclaration, kindCompactConstructorDeclaration,
		kindClassBody, kindInterfaceBody, kindEnumBody, kindStaticInitializer:
		return jvm.NotNested
	default:
		return outer
	}
}
