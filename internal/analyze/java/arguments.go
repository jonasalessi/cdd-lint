package java

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// higherOrder are the Stream and collection methods that iterate through
// the function they receive.
var higherOrder = map[string]bool{
	"forEach": true, "forEachOrdered": true, "map": true, "mapToInt": true, "mapToLong": true,
	"mapToDouble": true, "mapToObj": true, "flatMap": true, "filter": true, "reduce": true,
	"anyMatch": true, "allMatch": true, "noneMatch": true, "removeIf": true, "replaceAll": true,
	"takeWhile": true, "dropWhile": true, "peek": true, "sorted": true, "iterate": true,
}

// functionArguments counts each function passed in one call: a lambda, a
// method reference or an anonymous class, inside parentheses or a cast or
// not. Each counts at the argument.
func functionArguments(c *collector, n *ts.Node) {
	for _, child := range treesitter.NamedChildren(n) {
		argument := child
		if isFunction(c.g, &argument) {
			c.Count(config.ItemFunctionArgument, config.ConstructFunctionArgument, &argument)
		}
	}
}

// isFunction reports whether an argument is a function.
func isFunction(g *grammar, n *ts.Node) bool {
	switch n = unwrapped(g, n); g.kindOf(n) {
	case kindLambdaExpression, kindMethodReference:
		return true
	case kindObjectCreationExpression:
		return g.childOfKind(n, kindClassBody) != nil
	default:
		return false
	}
}

// unwrapped returns the expression inside the parentheses and casts around
// n, such as the lambda of `(Runnable) () -> {}`.
func unwrapped(g *grammar, n *ts.Node) *ts.Node {
	for {
		switch g.kindOf(n) {
		case kindParenthesizedExpression:
			n = g.firstCode(n)
		case kindCastExpression:
			n = n.ChildByFieldId(g.fields.value)
		default:
			return n
		}
	}
}

// methodInvocation records the name the call is made on, which may be a
// type (`Money.of(1)`), and sights a higher-order iteration whose argument
// no function-argument occurrence covers, such as `xs.forEach(handler)`.
func methodInvocation(c *collector, n *ts.Node) {
	if object := n.ChildByFieldId(c.g.fields.object); c.g.kindOf(object) == kindIdentifier {
		c.Ref([]string{c.Text(object)}, jvm.FormExpression, treesitter.SpanOf(object))
	}
	name := n.ChildByFieldId(c.g.fields.name)
	if name != nil && higherOrder[c.Text(name)] && passesOnlyValues(c.g, n.ChildByFieldId(c.g.fields.arguments)) {
		c.Sight(config.ConstructHigherOrderIteration, name)
	}
}

// passesOnlyValues reports whether an argument list holds arguments and no
// function. `s.sorted()` has none and iterates through nothing given.
func passesOnlyValues(g *grammar, arguments *ts.Node) bool {
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return false
	}
	return !slices.ContainsFunc(treesitter.NamedChildren(arguments), func(argument ts.Node) bool {
		return isFunction(g, &argument)
	})
}
