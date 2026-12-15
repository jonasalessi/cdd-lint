package java

import (
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
	javabind "github.com/tree-sitter/tree-sitter-java/bindings/go"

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
	kindProgram kind = iota + 1
	kindPackageDeclaration
	kindImportDeclaration
	kindModuleDeclaration
	kindScopedIdentifier
	kindAsterisk
	kindClassDeclaration
	kindInterfaceDeclaration
	kindEnumDeclaration
	kindRecordDeclaration
	kindAnnotationTypeDeclaration
	kindMethodDeclaration
	kindConstructorDeclaration
	kindCompactConstructorDeclaration
	kindStaticInitializer
	kindModifiers
	kindIfStatement
	kindSwitchLabel
	kindGuard
	kindTernaryExpression
	kindForStatement
	kindEnhancedForStatement
	kindWhileStatement
	kindDoStatement
	kindBinaryExpression
	kindTryStatement
	kindTryWithResourcesStatement
	kindResource
	kindCatchClause
	kindCatchFormalParameter
	kindFinallyClause
	kindThrowStatement
	kindThrows
	kindSuperclass
	kindSuperInterfaces
	kindExtendsInterfaces
	kindTypeList
	kindObjectCreationExpression
	kindClassBody
	kindInterfaceBody
	kindEnumBody
	kindEnumBodyDeclarations
	kindFieldDeclaration
	kindConstantDeclaration
	kindLocalVariableDeclaration
	kindVariableDeclarator
	kindFormalParameter
	kindSpreadParameter
	kindInferredParameters
	kindLambdaExpression
	kindMethodReference
	kindMethodInvocation
	kindFieldAccess
	kindArgumentList
	kindParenthesizedExpression
	kindCastExpression
	kindTypeParameter
	kindTypePattern
	kindInstanceofExpression
	kindMarkerAnnotation
	kindAnnotation
	kindGenericType
	kindScopedTypeIdentifier
	kindIdentifier
	kindTypeIdentifier
	kindLineComment
	kindBlockComment
	kindCount
)

// kindNames maps each kind to its exact node name in the
// tree-sitter/tree-sitter-java v0.23.5 grammar.
var kindNames = [kindCount]string{
	kindProgram:                       "program",
	kindPackageDeclaration:            "package_declaration",
	kindImportDeclaration:             "import_declaration",
	kindModuleDeclaration:             "module_declaration",
	kindScopedIdentifier:              "scoped_identifier",
	kindAsterisk:                      "asterisk",
	kindClassDeclaration:              "class_declaration",
	kindInterfaceDeclaration:          "interface_declaration",
	kindEnumDeclaration:               "enum_declaration",
	kindRecordDeclaration:             "record_declaration",
	kindAnnotationTypeDeclaration:     "annotation_type_declaration",
	kindMethodDeclaration:             "method_declaration",
	kindConstructorDeclaration:        "constructor_declaration",
	kindCompactConstructorDeclaration: "compact_constructor_declaration",
	kindStaticInitializer:             "static_initializer",
	kindModifiers:                     "modifiers",
	kindIfStatement:                   "if_statement",
	kindSwitchLabel:                   "switch_label",
	kindGuard:                         "guard",
	kindTernaryExpression:             "ternary_expression",
	kindForStatement:                  "for_statement",
	kindEnhancedForStatement:          "enhanced_for_statement",
	kindWhileStatement:                "while_statement",
	kindDoStatement:                   "do_statement",
	kindBinaryExpression:              "binary_expression",
	kindTryStatement:                  "try_statement",
	kindTryWithResourcesStatement:     "try_with_resources_statement",
	kindResource:                      "resource",
	kindCatchClause:                   "catch_clause",
	kindCatchFormalParameter:          "catch_formal_parameter",
	kindFinallyClause:                 "finally_clause",
	kindThrowStatement:                "throw_statement",
	kindThrows:                        "throws",
	kindSuperclass:                    "superclass",
	kindSuperInterfaces:               "super_interfaces",
	kindExtendsInterfaces:             "extends_interfaces",
	kindTypeList:                      "type_list",
	kindObjectCreationExpression:      "object_creation_expression",
	kindClassBody:                     "class_body",
	kindInterfaceBody:                 "interface_body",
	kindEnumBody:                      "enum_body",
	kindEnumBodyDeclarations:          "enum_body_declarations",
	kindFieldDeclaration:              "field_declaration",
	kindConstantDeclaration:           "constant_declaration",
	kindLocalVariableDeclaration:      "local_variable_declaration",
	kindVariableDeclarator:            "variable_declarator",
	kindFormalParameter:               "formal_parameter",
	kindSpreadParameter:               "spread_parameter",
	kindInferredParameters:            "inferred_parameters",
	kindLambdaExpression:              "lambda_expression",
	kindMethodReference:               "method_reference",
	kindMethodInvocation:              "method_invocation",
	kindFieldAccess:                   "field_access",
	kindArgumentList:                  "argument_list",
	kindParenthesizedExpression:       "parenthesized_expression",
	kindCastExpression:                "cast_expression",
	kindTypeParameter:                 "type_parameter",
	kindTypePattern:                   "type_pattern",
	kindInstanceofExpression:          "instanceof_expression",
	kindMarkerAnnotation:              "marker_annotation",
	kindAnnotation:                    "annotation",
	kindGenericType:                   "generic_type",
	kindScopedTypeIdentifier:          "scoped_type_identifier",
	kindIdentifier:                    "identifier",
	kindTypeIdentifier:                "type_identifier",
	kindLineComment:                   "line_comment",
	kindBlockComment:                  "block_comment",
}

// Grammar field names the analyzer navigates by. This grammar names every
// position the rules need, so nothing is reached by child index.
const (
	fieldName        = "name"
	fieldAlternative = "alternative"
	fieldCondition   = "condition"
	fieldOperator    = "operator"
	fieldBody        = "body"
	fieldType        = "type"
	fieldParameters  = "parameters"
	fieldObject      = "object"
	fieldField       = "field"
	fieldArguments   = "arguments"
	fieldValue       = "value"
)

// fields holds the numeric field ids of the grammar.
type fields struct {
	name, alternative, condition uint16
	operator, body, kindType     uint16
	parameters, object, field    uint16
	arguments, value             uint16
}

// grammar is the Java parse table plus the symbol and field ids resolved
// from it.
type grammar struct {
	lang   *ts.Language
	byID   []kind
	fields fields
}

// newGrammar resolves every kind and field the analyzer uses against lang.
func newGrammar(lang *ts.Language) *grammar {
	g := &grammar{lang: lang, byID: make([]kind, lang.NodeKindCount()+1)}
	for k := kindOther + 1; k < kindCount; k++ {
		if id := lang.IdForNodeKind(kindNames[k], true); id != 0 && int(id) < len(g.byID) {
			g.byID[id] = k
		}
	}
	g.fields = newFields(lang)
	return g
}

// newFields resolves the field ids the rules navigate by.
func newFields(lang *ts.Language) fields {
	return fields{
		name:        lang.FieldIdForName(fieldName),
		alternative: lang.FieldIdForName(fieldAlternative),
		condition:   lang.FieldIdForName(fieldCondition),
		operator:    lang.FieldIdForName(fieldOperator),
		body:        lang.FieldIdForName(fieldBody),
		kindType:    lang.FieldIdForName(fieldType),
		parameters:  lang.FieldIdForName(fieldParameters),
		object:      lang.FieldIdForName(fieldObject),
		field:       lang.FieldIdForName(fieldField),
		arguments:   lang.FieldIdForName(fieldArguments),
		value:       lang.FieldIdForName(fieldValue),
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

// firstCode returns the first named child of n that is not a comment, nil
// when there is none.
func (g *grammar) firstCode(n *ts.Node) *ts.Node {
	for _, child := range treesitter.NamedChildren(n) {
		candidate := child
		if !g.isComment(&candidate) {
			return &candidate
		}
	}
	return nil
}

// sharedGrammar builds the parse table once for process-wide sharing. The
// table is immutable after construction and lives in the C library.
var sharedGrammar = sync.OnceValue(func() *grammar {
	return newGrammar(ts.NewLanguage(javabind.Language()))
})
