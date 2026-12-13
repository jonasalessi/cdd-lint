package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loop counts one loop on its keyword, plus one nested loop when it is
// written inside another loop of the same function.
func loop(c *collector, n *ts.Node) {
	keyword := n.Child(0)
	c.Count(config.ItemLoop, config.ConstructLoop, keyword)
	c.CountNesting(nesting(c.g, n), keyword)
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

// nesting finds the loop that encloses n before a function or a type body
// does. A lambda or an anonymous function on the way leaves it unsure
// whether n runs once per turn of that loop.
func nesting(g *grammar, n *ts.Node) jvm.Nesting {
	inLambda := false
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch g.kindOf(p) {
		case kindForStatement, kindWhileStatement, kindDoWhileStatement:
			return jvm.Enclosed(inLambda)
		case kindLambdaLiteral, kindAnonymousFunction:
			inLambda = true
		case kindFunctionDeclaration, kindClassBody, kindEnumClassBody, kindAnonymousInitializer,
			kindSecondaryConstructor, kindGetter, kindSetter:
			return jvm.NotNested
		}
	}
	return jvm.NotNested
}
