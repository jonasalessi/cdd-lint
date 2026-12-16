package kotlin

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// classLiteral is the member of `Foo::class`, a class reference rather than
// a callable one.
const classLiteral = "class"

// higherOrder are the collection and sequence functions that iterate
// through the function they receive.
var higherOrder = map[string]bool{
	"forEach": true, "forEachIndexed": true, "map": true, "mapIndexed": true, "mapNotNull": true,
	"flatMap": true, "filter": true, "filterNot": true, "filterIndexed": true, "reduce": true,
	"fold": true, "any": true, "all": true, "none": true, "count": true, "find": true,
	"first": true, "firstOrNull": true, "sumOf": true, "groupBy": true, "associate": true,
	"associateBy": true, "partition": true, "sortedBy": true, "takeWhile": true, "dropWhile": true,
	"onEach": true, "removeIf": true, "removeAll": true, "repeat": true,
}

// call records a callee that is a plain name, which may be a constructor
// (`Money(1)`), counts a trailing lambda as a function argument, and sights a
// higher-order iteration whose argument no function-argument occurrence
// covers, such as `xs.filter(p)`.
func call(c *collector, n *ts.Node) {
	callee := treesitter.FirstNamedChild(n)
	if c.g.kindOf(callee) == kindIdentifier {
		c.Ref([]string{c.Text(callee)}, jvm.FormCall, treesitter.SpanOf(callee))
	}
	if trailing := c.g.childOfKind(n, kindAnnotatedLambda); trailing != nil {
		c.Count(config.ItemFunctionArgument, config.ConstructFunctionArgument, trailing)
	}
	if name := calleeName(c.g, callee); higherOrder[c.Text(name)] && passesOnlyValues(c.g, c.Src, n, c.up.Up(1)) {
		c.Sight(config.ConstructHigherOrderIteration, name)
	}
}

// passesOnlyValues reports whether the call n, whose parent is outer, has
// arguments and none of them is a function. `xs.first()` has none and
// iterates through nothing given.
func passesOnlyValues(g *grammar, src []byte, n *ts.Node, outer *frame) bool {
	arguments := g.childOfKind(n, kindValueArguments)
	return arguments != nil && arguments.NamedChildCount() > 0 && !passesFunction(g, src, n, outer)
}

// calleeName returns the name a call invokes: the callee itself or the
// member a navigation ends with.
func calleeName(g *grammar, callee *ts.Node) *ts.Node {
	if g.kindOf(callee) != kindNavigationExpression {
		return callee
	}
	return memberOf(callee)
}

// valueArgument counts an argument that is a function: a lambda, an
// anonymous function or a callable reference, `::f` or `Type::f`. A named
// argument's value is its last child.
func valueArgument(c *collector, n *ts.Node) {
	if value := lastCode(c.g, n); value != nil && isFunction(c.g, c.Src, value) {
		c.Count(config.ItemFunctionArgument, config.ConstructFunctionArgument, value)
	}
}

// isFunction reports whether an argument value is a function.
func isFunction(g *grammar, src []byte, n *ts.Node) bool {
	switch g.kindOf(n) {
	case kindLambdaLiteral, kindAnonymousFunction, kindCallableReference:
		return true
	case kindNavigationExpression:
		return hasToken(n, g.tokens.memberRef) && treesitter.Text(memberOf(n), src) != classLiteral
	default:
		return false
	}
}

// passesFunction reports whether the call n, whose parent is outer,
// receives a function: a trailing lambda or a function argument.
func passesFunction(g *grammar, src []byte, n *ts.Node, outer *frame) bool {
	if g.childOfKind(n, kindAnnotatedLambda) != nil || takesTrailingLambda(g, n, outer) {
		return true
	}
	arguments := g.childOfKind(n, kindValueArguments)
	return arguments != nil && slices.ContainsFunc(treesitter.NamedChildren(arguments), func(argument ts.Node) bool {
		value := lastCode(g, &argument)
		return value != nil && isFunction(g, src, value)
	})
}

// takesTrailingLambda reports whether the call n is the callee of outer, its
// parent, and outer adds a trailing lambda: the grammar reads
// `repeat(3) { }` as the call `repeat(3)` called with the lambda.
func takesTrailingLambda(g *grammar, n *ts.Node, outer *frame) bool {
	if kindAt(outer) != kindCallExpression || treesitter.FirstNamedChild(&outer.node).Id() != n.Id() {
		return false
	}
	return g.childOfKind(&outer.node, kindAnnotatedLambda) != nil
}

// lastCode returns the last named child of n that is not a comment.
func lastCode(g *grammar, n *ts.Node) *ts.Node {
	children := g.code(n)
	if len(children) == 0 {
		return nil
	}
	return &children[len(children)-1]
}
