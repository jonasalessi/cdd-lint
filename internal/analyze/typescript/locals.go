package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// locals counts the local variables of a statement and binds every name
// declared inside it in its scope, keeping the declared names out of the
// mentions.
type locals struct {
	g      *grammar
	src    []byte
	scopes *localScopes
	// skip holds the ids of the name nodes that are not mentions.
	skip   map[uintptr]bool
	ledger *ledger
}

// variableDeclarator counts a local variable and binds its names in the
// enclosing scope. A top-level declarator binds module-level names, which
// the first pass already holds.
func (l *locals) variableDeclarator(n *ts.Node) {
	l.ledger.occur(config.ItemLocalVariable, treesitter.SpanOf(n))
	binding := bindingOfDeclarator(l.g, n, l.src)
	l.declarePattern(field(n, l.g.fields.name), n.Parent(), binding)
}

// fieldDefinition counts a class field as a local variable.
func (l *locals) fieldDefinition(n *ts.Node) {
	l.ledger.occur(config.ItemLocalVariable, treesitter.SpanOf(n))
}

// forInBinding counts and binds the variable of a for...of, for...in or
// for await loop. A binding with `let`, `const` or `var` declares a local;
// one without assigns to an existing name.
func (l *locals) forInBinding(n *ts.Node) {
	if field(n, l.g.fields.kind) == nil {
		return
	}
	binding := field(n, l.g.fields.left)
	l.ledger.occur(config.ItemLocalVariable, treesitter.SpanOf(binding))
	l.declarePattern(binding, n, bound(bindingUnknown))
}

// catchParameter binds the parameter of a `catch` block.
func (l *locals) catchParameter(n *ts.Node) {
	l.declarePattern(field(n, l.g.fields.parameter), n, bound(bindingUnknown))
}

// parameter binds the names of a function parameter, classified by its
// type annotation.
func (l *locals) parameter(n *ts.Node) {
	binding := bindingOfAnnotation(l.g, field(n, l.g.fields.typ), l.src)
	l.declarePattern(field(n, l.g.fields.pattern), n, binding)
}

// arrowFunction binds the lone parameter of `x => ...`.
func (l *locals) arrowFunction(n *ts.Node) {
	l.declarePattern(field(n, l.g.fields.parameter), n, bound(bindingUnknown))
}

// expressionName keeps the name of a named function or class expression
// out of the mentions; the name is visible only inside the expression.
func (l *locals) expressionName(n *ts.Node) {
	l.skipName(n)
}

// functionDeclaration binds a nested function in its enclosing scope.
func (l *locals) functionDeclaration(n *ts.Node) {
	l.declareName(n, bindingFunction, false)
}

// typeDeclaration binds a nested class or enum as a value and a type.
func (l *locals) typeDeclaration(n *ts.Node) {
	l.declareName(n, bindingType, true)
}

// typeOnlyDeclaration binds a nested interface or type alias as a type.
func (l *locals) typeOnlyDeclaration(n *ts.Node) {
	name := l.skipName(n)
	if scope, ok := nearestScope(l.g, n.Parent()); ok && name != "" {
		l.scopes.declareType(scope, name, isFunctionAliasOf(l.g, n))
	}
}

// typeParameter binds a type parameter on the declaration that owns it.
func (l *locals) typeParameter(n *ts.Node) {
	name := l.skipName(n)
	if owner := n.Parent(); owner != nil && owner.Parent() != nil && name != "" {
		l.scopes.declareType(owner.Parent().Id(), name, false)
	}
}

// declareName binds the name of a nested declaration in its enclosing
// scope; asType binds it as a type too.
func (l *locals) declareName(n *ts.Node, binding bindingKind, asType bool) {
	name := l.skipName(n)
	scope, ok := nearestScope(l.g, n.Parent())
	if !ok || name == "" {
		return
	}
	l.scopes.declareValue(scope, name, bound(binding))
	if asType {
		l.scopes.declareType(scope, name, false)
	}
}

// skipName keeps the name of a declaration out of the mentions and returns
// it.
func (l *locals) skipName(n *ts.Node) string {
	name := field(n, l.g.fields.name)
	if name == nil {
		return ""
	}
	l.skip[name.Id()] = true
	return treesitter.Text(name, l.src)
}

// declarePattern binds every name of pattern as binding, in the scope
// nearest to from. The names are declarations, never mentions.
func (l *locals) declarePattern(pattern, from *ts.Node, binding bindingInfo) {
	names := bindingNames(l.g, pattern)
	for i := range names {
		l.skip[names[i].Id()] = true
	}
	scope, ok := nearestScope(l.g, from)
	if !ok {
		return
	}
	for i := range names {
		l.scopes.declareValue(scope, treesitter.Text(&names[i], l.src), binding)
	}
}

// nearestScope returns the first scope node from n upwards. It reports
// false at the top level, where names are module-level.
func nearestScope(g *grammar, n *ts.Node) (uintptr, bool) {
	for p := n; p != nil; p = p.Parent() {
		if isScope(g.kindOf(p)) {
			return p.Id(), true
		}
	}
	return 0, false
}

// isScope reports whether a node of kind k opens a scope.
func isScope(k kind) bool {
	switch k {
	case kindStatementBlock, kindSwitchBody, kindForStatement, kindForInStatement, kindCatchClause,
		kindArrowFunction, kindFunctionExpression, kindGeneratorFunction, kindFunctionDeclaration,
		kindGeneratorFunctionDeclaration, kindMethodDefinition, kindClass:
		return true
	default:
		return false
	}
}
