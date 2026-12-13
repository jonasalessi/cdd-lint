package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// Predefined types that say nothing about what a name holds, and the named
// type of every function.
const (
	typeAny      = "any"
	typeUnknown  = "unknown"
	typeFunction = "Function"
)

// bindingOfDeclarator classifies what a variable declarator binds: its
// initializer decides first, then its type annotation.
func bindingOfDeclarator(g *grammar, declarator *ts.Node, src []byte) bindingInfo {
	if value := declarator.ChildByFieldId(g.fields.value); value != nil {
		if b := bindingOfValue(g, value); b != bindingUnknown {
			return bound(b)
		}
	}
	return bindingOfAnnotation(g, declarator.ChildByFieldId(g.fields.typ), src)
}

// bindingOfValue classifies an initializer. A function literal is a
// function, a class expression is a type, and a literal or a `new` holds no
// function; anything else, such as a call, may return one.
func bindingOfValue(g *grammar, value *ts.Node) bindingKind {
	switch g.kindOf(value) {
	case kindArrowFunction, kindFunctionExpression, kindGeneratorFunction:
		return bindingFunction
	case kindClass:
		return bindingType
	case kindNumber, kindString, kindTemplateString, kindTrue, kindFalse, kindNull,
		kindUndefined, kindRegex, kindObject, kindArray, kindNewExpression:
		return bindingValue
	default:
		return bindingUnknown
	}
}

// bindingOfAnnotation classifies a type annotation. A function type and
// Function are a sign of a function, a named type may alias one, and any,
// unknown or no annotation say nothing; every other type provably holds no
// function.
func bindingOfAnnotation(g *grammar, annotation *ts.Node, src []byte) bindingInfo {
	if annotation == nil {
		return bound(bindingUnknown)
	}
	typ := treesitter.FirstNamedChild(annotation)
	switch g.kindOf(typ) {
	case kindFunctionType:
		return bound(bindingSignal)
	case kindPredefinedType:
		return bound(bindingOfPredefined(treesitter.Text(typ, src)))
	case kindTypeIdentifier:
		return bindingOfTypeName(treesitter.Text(typ, src))
	default:
		return bound(bindingValue)
	}
}

// bindingOfPredefined classifies a predefined type such as string or any.
func bindingOfPredefined(name string) bindingKind {
	if name == typeAny || name == typeUnknown {
		return bindingUnknown
	}
	return bindingValue
}

// bindingOfTypeName classifies a named type: Function is a sign, any other
// name is classified once its declaration is known.
func bindingOfTypeName(name string) bindingInfo {
	if name == typeFunction {
		return bound(bindingSignal)
	}
	return bindingInfo{kind: bindingNamed, typeName: name}
}

// bindingNames returns the identifiers a binding pattern declares:
// `x`, `{ a, b: c }`, `[d, ...e]` and `{ f = 1 }`. A default value is an
// expression, not a binding, and is left out.
func bindingNames(g *grammar, pattern *ts.Node) []ts.Node {
	if pattern == nil {
		return nil
	}
	switch g.kindOf(pattern) {
	case kindIdentifier, kindShorthandPropertyIdentifierPattern:
		return []ts.Node{*pattern}
	case kindObjectPattern, kindArrayPattern, kindRestPattern:
		return childBindingNames(g, pattern)
	case kindPairPattern:
		return bindingNames(g, pattern.ChildByFieldId(g.fields.value))
	case kindAssignmentPattern, kindObjectAssignmentPattern:
		return bindingNames(g, pattern.ChildByFieldId(g.fields.left))
	default:
		return nil
	}
}

// childBindingNames collects the names of every named child of pattern.
func childBindingNames(g *grammar, pattern *ts.Node) []ts.Node {
	var out []ts.Node
	for _, child := range treesitter.NamedChildren(pattern) {
		c := child
		out = append(out, bindingNames(g, &c)...)
	}
	return out
}
