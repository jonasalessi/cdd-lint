package typescript

import (
	"fmt"
	"path"
	"strings"
	"sync"

	ts "github.com/tree-sitter/go-tree-sitter"
	tsbind "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

// Source extensions. The plain grammar and the TSX grammar are mutually
// exclusive: JSX syntax does not parse with the plain grammar, and a legacy
// `<Type>expr` cast does not parse with the TSX one, so the extension picks
// the grammar and there is no fallback.
const (
	extTS  = ".ts"
	extTSX = ".tsx"
	extMTS = ".mts"
	extCTS = ".cts"
)

var typeScriptExtensions = [...]string{extTS, extTSX, extMTS, extCTS}

// kind is this package's dense id for the tree-sitter node kinds the
// analyzer reacts to. Grammar symbol ids are resolved once, when the
// analyzer is built, so the traversal compares integers instead of paying
// for a string per node across the cgo boundary.
type kind uint8

// kindOther is the zero value: every node the analyzer does not care about.
const kindOther kind = 0

const (
	kindProgram kind = iota + 1
	kindEmptyStatement
	kindExpressionStatement
	kindExportStatement
	kindExportClause
	kindExportSpecifier
	kindNamespaceExport
	kindImportStatement
	kindImportClause
	kindImportRequireClause
	kindNamedImports
	kindImportSpecifier
	kindNamespaceImport
	kindAmbientDeclaration
	kindModule
	kindInternalModule
	kindClassDeclaration
	kindAbstractClassDeclaration
	kindClass
	kindInterfaceDeclaration
	kindEnumDeclaration
	kindTypeAliasDeclaration
	kindFunctionDeclaration
	kindGeneratorFunctionDeclaration
	kindFunctionSignature
	kindFunctionExpression
	kindGeneratorFunction
	kindArrowFunction
	kindMethodDefinition
	kindLexicalDeclaration
	kindVariableDeclaration
	kindVariableDeclarator
	kindPublicFieldDefinition
	kindStatementBlock
	kindSwitchBody
	kindIfStatement
	kindElseClause
	kindSwitchCase
	kindSwitchDefault
	kindTernaryExpression
	kindForStatement
	kindForInStatement
	kindWhileStatement
	kindDoStatement
	kindBinaryExpression
	kindAugmentedAssignmentExpression
	kindTryStatement
	kindCatchClause
	kindFinallyClause
	kindThrowStatement
	kindExtendsClause
	kindImplementsClause
	kindExtendsTypeClause
	kindCallExpression
	kindNewExpression
	kindArguments
	kindMemberExpression
	kindSubscriptExpression
	kindOptionalChain
	kindNestedTypeIdentifier
	kindDecorator
	kindJSXAttribute
	kindJSXExpression
	kindIdentifier
	kindTypeIdentifier
	kindShorthandPropertyIdentifier
	kindShorthandPropertyIdentifierPattern
	kindRequiredParameter
	kindOptionalParameter
	kindTypeParameters
	kindTypeParameter
	kindTypeAnnotation
	kindFunctionType
	kindPredefinedType
	kindLiteralType
	kindObjectType
	kindArrayType
	kindTupleType
	kindObjectPattern
	kindArrayPattern
	kindPairPattern
	kindRestPattern
	kindAssignmentPattern
	kindObjectAssignmentPattern
	kindUndefined
	kindNumber
	kindString
	kindTemplateString
	kindTrue
	kindFalse
	kindNull
	kindRegex
	kindObject
	kindArray
	kindTokenOptionalChain
	kindTokenAnd
	kindTokenOr
	kindTokenNullish
	kindTokenAndAssign
	kindTokenOrAssign
	kindTokenNullishAssign
	kindCount
)

// firstToken is the first kind that names an anonymous token rather than a
// named node.
const firstToken = kindTokenOptionalChain

// kindNames maps each kind to its exact node name in the
// tree-sitter-typescript v0.23.2 grammar; both grammars share the names.
var kindNames = [kindCount]string{
	kindProgram:                            "program",
	kindEmptyStatement:                     "empty_statement",
	kindExpressionStatement:                "expression_statement",
	kindExportStatement:                    "export_statement",
	kindExportClause:                       "export_clause",
	kindExportSpecifier:                    "export_specifier",
	kindNamespaceExport:                    "namespace_export",
	kindImportStatement:                    "import_statement",
	kindImportClause:                       "import_clause",
	kindImportRequireClause:                "import_require_clause",
	kindNamedImports:                       "named_imports",
	kindImportSpecifier:                    "import_specifier",
	kindNamespaceImport:                    "namespace_import",
	kindAmbientDeclaration:                 "ambient_declaration",
	kindModule:                             "module",
	kindInternalModule:                     "internal_module",
	kindClassDeclaration:                   "class_declaration",
	kindAbstractClassDeclaration:           "abstract_class_declaration",
	kindClass:                              "class",
	kindInterfaceDeclaration:               "interface_declaration",
	kindEnumDeclaration:                    "enum_declaration",
	kindTypeAliasDeclaration:               "type_alias_declaration",
	kindFunctionDeclaration:                "function_declaration",
	kindGeneratorFunctionDeclaration:       "generator_function_declaration",
	kindFunctionSignature:                  "function_signature",
	kindFunctionExpression:                 "function_expression",
	kindGeneratorFunction:                  "generator_function",
	kindArrowFunction:                      "arrow_function",
	kindMethodDefinition:                   "method_definition",
	kindLexicalDeclaration:                 "lexical_declaration",
	kindVariableDeclaration:                "variable_declaration",
	kindVariableDeclarator:                 "variable_declarator",
	kindPublicFieldDefinition:              "public_field_definition",
	kindStatementBlock:                     "statement_block",
	kindSwitchBody:                         "switch_body",
	kindIfStatement:                        "if_statement",
	kindElseClause:                         "else_clause",
	kindSwitchCase:                         "switch_case",
	kindSwitchDefault:                      "switch_default",
	kindTernaryExpression:                  "ternary_expression",
	kindForStatement:                       "for_statement",
	kindForInStatement:                     "for_in_statement",
	kindWhileStatement:                     "while_statement",
	kindDoStatement:                        "do_statement",
	kindBinaryExpression:                   "binary_expression",
	kindAugmentedAssignmentExpression:      "augmented_assignment_expression",
	kindTryStatement:                       "try_statement",
	kindCatchClause:                        "catch_clause",
	kindFinallyClause:                      "finally_clause",
	kindThrowStatement:                     "throw_statement",
	kindExtendsClause:                      "extends_clause",
	kindImplementsClause:                   "implements_clause",
	kindExtendsTypeClause:                  "extends_type_clause",
	kindCallExpression:                     "call_expression",
	kindNewExpression:                      "new_expression",
	kindArguments:                          "arguments",
	kindMemberExpression:                   "member_expression",
	kindSubscriptExpression:                "subscript_expression",
	kindOptionalChain:                      "optional_chain",
	kindNestedTypeIdentifier:               "nested_type_identifier",
	kindDecorator:                          "decorator",
	kindJSXAttribute:                       "jsx_attribute",
	kindJSXExpression:                      "jsx_expression",
	kindIdentifier:                         "identifier",
	kindTypeIdentifier:                     "type_identifier",
	kindShorthandPropertyIdentifier:        "shorthand_property_identifier",
	kindShorthandPropertyIdentifierPattern: "shorthand_property_identifier_pattern",
	kindRequiredParameter:                  "required_parameter",
	kindOptionalParameter:                  "optional_parameter",
	kindTypeParameters:                     "type_parameters",
	kindTypeParameter:                      "type_parameter",
	kindTypeAnnotation:                     "type_annotation",
	kindFunctionType:                       "function_type",
	kindPredefinedType:                     "predefined_type",
	kindLiteralType:                        "literal_type",
	kindObjectType:                         "object_type",
	kindArrayType:                          "array_type",
	kindTupleType:                          "tuple_type",
	kindObjectPattern:                      "object_pattern",
	kindArrayPattern:                       "array_pattern",
	kindPairPattern:                        "pair_pattern",
	kindRestPattern:                        "rest_pattern",
	kindAssignmentPattern:                  "assignment_pattern",
	kindObjectAssignmentPattern:            "object_assignment_pattern",
	kindUndefined:                          "undefined",
	kindNumber:                             "number",
	kindString:                             "string",
	kindTemplateString:                     "template_string",
	kindTrue:                               "true",
	kindFalse:                              "false",
	kindNull:                               "null",
	kindRegex:                              "regex",
	kindObject:                             "object",
	kindArray:                              "array",
	kindTokenOptionalChain:                 "?.",
	kindTokenAnd:                           "&&",
	kindTokenOr:                            "||",
	kindTokenNullish:                       "??",
	kindTokenAndAssign:                     "&&=",
	kindTokenOrAssign:                      "||=",
	kindTokenNullishAssign:                 "??=",
}

// grammar is one parse table plus the symbol and field ids resolved from it.
type grammar struct {
	lang   *ts.Language
	byID   []kind
	fields fields
}

// newGrammar resolves every kind and field the analyzer uses against lang.
// It walks every symbol, because one node name can stand for several
// symbol ids (aliases), and the traversal must recognize all of them.
func newGrammar(lang *ts.Language) *grammar {
	byName := kindsByName()
	count := lang.NodeKindCount()
	g := &grammar{lang: lang, byID: make([]kind, count+1), fields: newFields(lang)}
	for id := range count {
		symbol := uint16(id)
		g.byID[id] = byName[symbolName{lang.NodeKindForId(symbol), lang.NodeKindIsNamed(symbol)}]
	}
	return g
}

// symbolName is a node name plus whether the node is named; a named node
// and an anonymous token can share a name.
type symbolName struct {
	name  string
	named bool
}

// kindsByName indexes kindNames by name and namedness.
func kindsByName() map[symbolName]kind {
	out := make(map[symbolName]kind, kindCount)
	for k := kindOther + 1; k < kindCount; k++ {
		out[symbolName{kindNames[k], k < firstToken}] = k
	}
	return out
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

// grammars holds the two parse tables an analyzer switches between.
type grammars struct {
	plain *grammar
	tsx   *grammar
}

// newGrammars builds both parse tables for process-wide sharing. The tables
// are immutable after construction and live in the C library.
func newGrammars() *grammars {
	return &grammars{
		plain: newGrammar(ts.NewLanguage(tsbind.LanguageTypescript())),
		tsx:   newGrammar(ts.NewLanguage(tsbind.LanguageTSX())),
	}
}

var sharedGrammars = sync.OnceValue(newGrammars)

// forPath returns the grammar that parses p, chosen by extension: .ts, .mts
// and .cts use the plain grammar, .tsx uses the TSX one. Any other
// extension is an error, never a silent guess.
func (gs *grammars) forPath(p string) (*grammar, error) {
	switch strings.ToLower(path.Ext(p)) {
	case extTS, extMTS, extCTS:
		return gs.plain, nil
	case extTSX:
		return gs.tsx, nil
	default:
		return nil, fmt.Errorf("%s: unsupported TypeScript extension %q", p, path.Ext(p))
	}
}
