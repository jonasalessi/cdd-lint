package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loop counts one loop on its keyword, plus one nested loop when it is
// written inside another loop of the same function.
func loop(c *collector, n *ts.Node) {
	keyword := n.Child(0)
	c.Count(config.ItemLoop, config.ConstructLoop, keyword)
	if isNested(c.g, n) {
		c.Count(config.ItemNestedLoop, config.ConstructNestedLoop, keyword)
	}
}

// forLoop counts a `for` like any loop, and its binding as one local
// variable, even when it destructures.
func forLoop(c *collector, n *ts.Node) {
	loop(c, n)
	for _, child := range c.g.code(n) {
		binding := child
		if c.g.kindOf(&binding) == kindVariableDeclaration || c.g.kindOf(&binding) == kindMultiVariableDeclaration {
			c.Add(config.ItemLocalVariable, &binding)
			return
		}
	}
}

// isNested reports whether another loop encloses n before a function, a
// lambda or a type body does: a loop in a lambda inside a loop belongs to
// the lambda, not to the outer loop.
func isNested(g *grammar, n *ts.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch g.kindOf(p) {
		case kindForStatement, kindWhileStatement, kindDoWhileStatement:
			return true
		case kindFunctionDeclaration, kindLambdaLiteral, kindAnonymousFunction, kindClassBody,
			kindEnumClassBody, kindAnonymousInitializer, kindSecondaryConstructor, kindGetter, kindSetter:
			return false
		}
	}
	return false
}
