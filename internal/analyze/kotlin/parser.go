package kotlin

import (
	"sync"

	ktbind "github.com/tree-sitter-grammars/tree-sitter-kotlin/bindings/go"
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// kind is this package's dense id for the tree-sitter node kinds the
// analyzer reacts to. Grammar symbol ids are resolved once, when the grammar
// is built, so the traversal compares integers instead of paying for a
// string per node across the cgo boundary.
type kind uint8

// kindOther is the zero value: every node the analyzer does not care about.
const kindOther kind = 0

const (
	kindSourceFile kind = iota + 1
	kindPackageHeader
	kindImport
	kindFileAnnotation
	kindQualifiedIdentifier
	kindClassDeclaration
	kindObjectDeclaration
	kindCompanionObject
	kindObjectLiteral
	kindFunctionDeclaration
	kindTypeAlias
	kindPropertyDeclaration
	kindModifiers
	kindClassModifier
	kindVariableDeclaration
	kindMultiVariableDeclaration
	kindPropertyDelegate
	kindGetter
	kindSetter
	kindFunctionBody
	kindClassBody
	kindEnumClassBody
	kindClassParameter
	kindParameter
	kindTypeParameter
	kindDelegationSpecifier
	kindConstructorInvocation
	kindExplicitDelegation
	kindUserType
	kindLambdaLiteral
	kindAnnotatedLambda
	kindAnonymousFunction
	kindAnonymousInitializer
	kindSecondaryConstructor
	kindCallableReference
	kindCallExpression
	kindValueArguments
	kindValueArgument
	kindNavigationExpression
	kindIfExpression
	kindWhenEntry
	kindForStatement
	kindWhileStatement
	kindDoWhileStatement
	kindBinaryExpression
	kindTryExpression
	kindCatchBlock
	kindFinallyBlock
	kindThrowExpression
	kindIdentifier
	kindLineComment
	kindBlockComment
	kindCount
)

// kindNames maps each kind to its exact node name in the
// tree-sitter-grammars/tree-sitter-kotlin v1.1.0 grammar.
var kindNames = [kindCount]string{
	kindSourceFile:               "source_file",
	kindPackageHeader:            "package_header",
	kindImport:                   "import",
	kindFileAnnotation:           "file_annotation",
	kindQualifiedIdentifier:      "qualified_identifier",
	kindClassDeclaration:         "class_declaration",
	kindObjectDeclaration:        "object_declaration",
	kindCompanionObject:          "companion_object",
	kindObjectLiteral:            "object_literal",
	kindFunctionDeclaration:      "function_declaration",
	kindTypeAlias:                "type_alias",
	kindPropertyDeclaration:      "property_declaration",
	kindModifiers:                "modifiers",
	kindClassModifier:            "class_modifier",
	kindVariableDeclaration:      "variable_declaration",
	kindMultiVariableDeclaration: "multi_variable_declaration",
	kindPropertyDelegate:         "property_delegate",
	kindGetter:                   "getter",
	kindSetter:                   "setter",
	kindFunctionBody:             "function_body",
	kindClassBody:                "class_body",
	kindEnumClassBody:            "enum_class_body",
	kindClassParameter:           "class_parameter",
	kindParameter:                "parameter",
	kindTypeParameter:            "type_parameter",
	kindDelegationSpecifier:      "delegation_specifier",
	kindConstructorInvocation:    "constructor_invocation",
	kindExplicitDelegation:       "explicit_delegation",
	kindUserType:                 "user_type",
	kindLambdaLiteral:            "lambda_literal",
	kindAnnotatedLambda:          "annotated_lambda",
	kindAnonymousFunction:        "anonymous_function",
	kindAnonymousInitializer:     "anonymous_initializer",
	kindSecondaryConstructor:     "secondary_constructor",
	kindCallableReference:        "callable_reference",
	kindCallExpression:           "call_expression",
	kindValueArguments:           "value_arguments",
	kindValueArgument:            "value_argument",
	kindNavigationExpression:     "navigation_expression",
	kindIfExpression:             "if_expression",
	kindWhenEntry:                "when_entry",
	kindForStatement:             "for_statement",
	kindWhileStatement:           "while_statement",
	kindDoWhileStatement:         "do_while_statement",
	kindBinaryExpression:         "binary_expression",
	kindTryExpression:            "try_expression",
	kindCatchBlock:               "catch_block",
	kindFinallyBlock:             "finally_block",
	kindThrowExpression:          "throw_expression",
	kindIdentifier:               "identifier",
	kindLineComment:              "line_comment",
	kindBlockComment:             "block_comment",
}

// Grammar field names the analyzer navigates by. The grammar has no
// `alternative`, `consequence`, `body` or `receiver` field, so the branches
// of an `if` and the parts of a navigation are reached by position instead.
const (
	fieldCondition = "condition"
	fieldName      = "name"
	fieldType      = "type"
	fieldOperator  = "operator"
)

// Anonymous tokens the analyzer looks for among a node's direct children.
// None of them has a named node of its own, so only
// IdForNodeKind(name, false) resolves them.
const (
	tokenStar      = "*"
	tokenVal       = "val"
	tokenVar       = "var"
	tokenInterface = "interface"
	tokenEnum      = "enum"
	tokenAssign    = "="
	tokenSafeCall  = "?."
	tokenMemberRef = "::"
	tokenRBrace    = "}"
)

// fields holds the numeric field ids of the grammar.
type fields struct {
	condition, name, kindType, operator uint16
}

// tokens holds the symbol ids of the anonymous tokens, which have no entry
// in byID because that table only holds named kinds.
type tokens struct {
	star, val, variable, interfaceKeyword uint16
	enum, assign, safeCall, memberRef     uint16
	rBrace                                uint16
}

// grammar is the Kotlin parse table plus the symbol, field and token ids
// resolved from it.
type grammar struct {
	lang   *ts.Language
	byID   []kind
	fields fields
	tokens tokens
}

// newGrammar resolves every kind, field and token the analyzer uses against
// lang.
func newGrammar(lang *ts.Language) *grammar {
	g := &grammar{lang: lang, byID: make([]kind, lang.NodeKindCount()+1)}
	for k := kindOther + 1; k < kindCount; k++ {
		if id := lang.IdForNodeKind(kindNames[k], true); id != 0 && int(id) < len(g.byID) {
			g.byID[id] = k
		}
	}
	g.fields = newFields(lang)
	g.tokens = newTokens(lang)
	return g
}

// newFields resolves the field ids the rules navigate by.
func newFields(lang *ts.Language) fields {
	return fields{
		condition: lang.FieldIdForName(fieldCondition),
		name:      lang.FieldIdForName(fieldName),
		kindType:  lang.FieldIdForName(fieldType),
		operator:  lang.FieldIdForName(fieldOperator),
	}
}

// newTokens resolves the anonymous tokens the rules look for.
func newTokens(lang *ts.Language) tokens {
	return tokens{
		star:             lang.IdForNodeKind(tokenStar, false),
		val:              lang.IdForNodeKind(tokenVal, false),
		variable:         lang.IdForNodeKind(tokenVar, false),
		interfaceKeyword: lang.IdForNodeKind(tokenInterface, false),
		enum:             lang.IdForNodeKind(tokenEnum, false),
		assign:           lang.IdForNodeKind(tokenAssign, false),
		safeCall:         lang.IdForNodeKind(tokenSafeCall, false),
		memberRef:        lang.IdForNodeKind(tokenMemberRef, false),
		rBrace:           lang.IdForNodeKind(tokenRBrace, false),
	}
}

// kindOf returns the analyzer's kind for n, kindOther when the node is not
// one the analyzer reacts to.
func (g *grammar) kindOf(n *ts.Node) kind {
	if n == nil {
		return kindOther
	}
	id := int(n.KindId())
	if id < 0 || id >= len(g.byID) {
		return kindOther
	}
	return g.byID[id]
}

// childOfKind returns the first named child of n with the given kind, nil
// when there is none.
func (g *grammar) childOfKind(n *ts.Node, k kind) *ts.Node {
	for _, child := range treesitter.NamedChildren(n) {
		candidate := child
		if g.kindOf(&candidate) == k {
			return &candidate
		}
	}
	return nil
}

// isComment reports whether n is a comment of either form.
func (g *grammar) isComment(n *ts.Node) bool {
	k := g.kindOf(n)
	return k == kindLineComment || k == kindBlockComment
}

// code returns the named children of n that are not comments.
func (g *grammar) code(n *ts.Node) []ts.Node {
	var out []ts.Node
	for _, child := range treesitter.NamedChildren(n) {
		c := child
		if !g.isComment(&c) {
			out = append(out, c)
		}
	}
	return out
}

// hasToken reports whether one of n's direct children is the anonymous
// token with the given symbol id.
func hasToken(n *ts.Node, token uint16) bool {
	return tokenChild(n, token) != nil
}

// tokenChild returns the direct child of n that is the anonymous token, nil
// when there is none.
func tokenChild(n *ts.Node, token uint16) *ts.Node {
	for i := uint(0); i < n.ChildCount(); i++ {
		if child := n.Child(i); child != nil && !child.IsNamed() && child.KindId() == token {
			return child
		}
	}
	return nil
}

// sharedGrammar builds the parse table once for process-wide sharing. The
// table is immutable after construction and lives in the C library.
var sharedGrammar = sync.OnceValue(func() *grammar {
	return newGrammar(ts.NewLanguage(ktbind.Language()))
})
