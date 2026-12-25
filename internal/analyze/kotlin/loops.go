package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loop counts one loop on its keyword, plus one nested loop when it is
// written inside another loop of the same function.
func loop(c *collector, n *ts.Node) {
	keyword := n.Child(0)
	c.Count(config.ItemLoop, config.ConstructLoop, keyword)
	c.CountNesting(loopsOf(c.up.Up(1)), keyword)
}

// forLoop counts a `for` like any loop, and its binding as one local
// variable, even when it destructures.
func forLoop(c *collector, n *ts.Node) {
	loop(c, n)
	for _, child := range treesitter.NamedChildren(n) {
		binding := child
		if c.g.kindOf(&binding) == kindVariableDeclaration || c.g.kindOf(&binding) == kindMultiVariableDeclaration {
			c.Add(config.ItemLocalVariable, &binding)
			return
		}
	}
}

// loopsInside returns the nesting of a loop written directly inside a node
// of kind k, given outer, the nesting of a loop written beside that node.
// A loop encloses what it holds up to a function or a type body; a lambda
// or an anonymous function on the way leaves it unsure whether that code
// runs once per turn of the loop.
func loopsInside(k kind, outer jvm.Nesting) jvm.Nesting {
	switch k {
	case kindForStatement, kindWhileStatement, kindDoWhileStatement:
		return jvm.Nested
	case kindLambdaLiteral, kindAnonymousFunction:
		return outer.InLambda()
	case kindFunctionDeclaration, kindClassBody, kindEnumClassBody, kindAnonymousInitializer,
		kindSecondaryConstructor, kindGetter, kindSetter:
		return jvm.NotNested
	default:
		return outer
	}
}
