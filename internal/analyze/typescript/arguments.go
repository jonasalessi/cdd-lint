package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// arguments counts the function literals passed as call arguments and
// records the names passed as arguments for settle. It also sights, and
// never counts, the higher-order calls, the function props and the
// decorators.
type arguments struct {
	g       *grammar
	src     []byte
	pending *pendingArguments
	ledger  *ledger
}

// callExpression counts the function arguments of a call and sights the
// higher-order iteration and Promise .catch() it may be.
func (a *arguments) callExpression(n *ts.Node) {
	a.callArguments(n)
	a.sightCallee(field(n, a.g.fields.function))
}

// callArguments classifies each argument of a call or a `new`.
func (a *arguments) callArguments(n *ts.Node) {
	args := field(n, a.g.fields.arguments)
	if a.g.kindOf(args) != kindArguments {
		return
	}
	callback := callbackMethods[a.calleeName(field(n, a.g.fields.function))]
	for _, child := range treesitter.NamedChildren(args) {
		arg := child
		a.argument(&arg, callback)
	}
}

// calleeName is the method or function name a call invokes: `map` in
// `xs.map(f)`, `setTimeout` in `setTimeout(f)`.
func (a *arguments) calleeName(callee *ts.Node) string {
	switch a.g.kindOf(callee) {
	case kindMemberExpression:
		return a.text(field(callee, a.g.fields.property))
	case kindIdentifier:
		return a.text(callee)
	default:
		return ""
	}
}

// argument counts a function literal and records a name or a member
// access for settle.
func (a *arguments) argument(arg *ts.Node, callback bool) {
	switch a.g.kindOf(arg) {
	case kindArrowFunction, kindFunctionExpression, kindGeneratorFunction:
		a.ledger.count(config.ItemFunctionArgument, config.ConstructFunctionArgument, arg)
	case kindIdentifier:
		a.pending.hold(nameRef{name: a.text(arg), at: treesitter.SpanOf(arg)}, callback, arg)
	case kindMemberExpression:
		a.memberArgument(arg, callback)
	}
}

// memberArgument records `obj.member` passed as an argument. Only a member
// of a namespace import or of an enum can be classified, so a member of
// anything that is not a plain name is judged at once, as a name with no
// proof either way.
func (a *arguments) memberArgument(arg *ts.Node, callback bool) {
	object := field(arg, a.g.fields.object)
	if a.g.kindOf(object) != kindIdentifier {
		a.ledger.judge(treesitter.SpanOf(arg), argumentVerdict(bindingUnknown, callback))
		return
	}
	ref := nameRef{name: a.text(object), member: a.text(field(arg, a.g.fields.property)), at: treesitter.SpanOf(arg)}
	a.pending.hold(ref, callback, arg)
}

// sightCallee sights `xs.map(...)` and its siblings, and `p.catch(...)`.
func (a *arguments) sightCallee(callee *ts.Node) {
	if a.g.kindOf(callee) != kindMemberExpression {
		return
	}
	method := a.text(field(callee, a.g.fields.property))
	at := treesitter.SpanOf(callee)
	if iterationMethods[method] {
		a.ledger.sight(config.ConstructHigherOrderIteration, at)
	}
	if method == promiseCatchMethod {
		a.ledger.sight(config.ConstructPromiseCatch, at)
	}
}

// jsxAttribute sights a function literal passed as a JSX prop, which is
// not a call argument.
func (a *arguments) jsxAttribute(n *ts.Node) {
	for _, child := range treesitter.NamedChildren(n) {
		value := child
		if a.g.kindOf(&value) != kindJSXExpression {
			continue
		}
		switch a.g.kindOf(treesitter.FirstNamedChild(&value)) {
		case kindArrowFunction, kindFunctionExpression:
			a.ledger.sight(config.ConstructFunctionProp, treesitter.SpanOf(&value))
		}
	}
}

// decorator is seen but never counted.
func (a *arguments) decorator(n *ts.Node) {
	a.ledger.sight(config.ConstructDecorator, treesitter.SpanOf(n))
}

// text returns the source text of n.
func (a *arguments) text(n *ts.Node) string {
	return treesitter.Text(n, a.src)
}
