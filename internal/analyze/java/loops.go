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
	c.CountNesting(nesting(c.g, n), keyword)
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

// nesting finds the loop that encloses n before a method or a type body
// does. A lambda on the way leaves it unsure whether n runs once per turn
// of that loop.
func nesting(g *grammar, n *ts.Node) jvm.Nesting {
	inLambda := false
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch g.kindOf(p) {
		case kindForStatement, kindEnhancedForStatement, kindWhileStatement, kindDoStatement:
			return jvm.Enclosed(inLambda)
		case kindLambdaExpression:
			inLambda = true
		case kindMethodDeclaration, kindConstructorDeclaration, kindCompactConstructorDeclaration,
			kindClassBody, kindInterfaceBody, kindEnumBody, kindStaticInitializer:
			return jvm.NotNested
		}
	}
	return jvm.NotNested
}
