package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loop counts one loop on its keyword, plus one nested loop when it is
// written inside another loop of the same method.
func loop(c *collector, n *ts.Node) {
	keyword := n.Child(0)
	c.Count(config.ItemLoop, config.ConstructLoop, keyword)
	if isNested(c.g, n) {
		c.Count(config.ItemNestedLoop, config.ConstructNestedLoop, keyword)
	}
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

// isNested reports whether another loop encloses n before a method, a
// lambda or a type body does: a loop in a lambda inside a loop belongs to
// the lambda, not to the outer loop.
func isNested(g *grammar, n *ts.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch g.kindOf(p) {
		case kindForStatement, kindEnhancedForStatement, kindWhileStatement, kindDoStatement:
			return true
		case kindMethodDeclaration, kindConstructorDeclaration, kindCompactConstructorDeclaration,
			kindLambdaExpression, kindClassBody, kindInterfaceBody, kindEnumBody, kindStaticInitializer:
			return false
		}
	}
	return false
}
