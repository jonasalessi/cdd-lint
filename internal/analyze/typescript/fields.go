package typescript

import ts "github.com/tree-sitter/go-tree-sitter"

// Grammar field names the analyzer navigates by.
const (
	fieldOperator    = "operator"
	fieldLeft        = "left"
	fieldRight       = "right"
	fieldName        = "name"
	fieldAlias       = "alias"
	fieldValue       = "value"
	fieldDeclaration = "declaration"
	fieldSource      = "source"
	fieldBody        = "body"
	fieldKind        = "kind"
	fieldType        = "type"
	fieldFunction    = "function"
	fieldArguments   = "arguments"
	fieldObject      = "object"
	fieldProperty    = "property"
	fieldModule      = "module"
	fieldPattern     = "pattern"
	fieldParameter   = "parameter"
	fieldParameters  = "parameters"
)

// fields holds the numeric field ids of one grammar.
type fields struct {
	operator, left, right, name, alias, value uint16
	declaration, source, body, kind, typ      uint16
	function, arguments, object, property     uint16
	module, pattern, parameter, parameters    uint16
}

// newFields resolves every field name against lang.
func newFields(lang *ts.Language) fields {
	return fields{
		operator: lang.FieldIdForName(fieldOperator), left: lang.FieldIdForName(fieldLeft),
		right: lang.FieldIdForName(fieldRight), name: lang.FieldIdForName(fieldName),
		alias: lang.FieldIdForName(fieldAlias), value: lang.FieldIdForName(fieldValue),
		declaration: lang.FieldIdForName(fieldDeclaration), source: lang.FieldIdForName(fieldSource),
		body: lang.FieldIdForName(fieldBody), kind: lang.FieldIdForName(fieldKind),
		typ: lang.FieldIdForName(fieldType), function: lang.FieldIdForName(fieldFunction),
		arguments: lang.FieldIdForName(fieldArguments), object: lang.FieldIdForName(fieldObject),
		property: lang.FieldIdForName(fieldProperty), module: lang.FieldIdForName(fieldModule),
		pattern: lang.FieldIdForName(fieldPattern), parameter: lang.FieldIdForName(fieldParameter),
		parameters: lang.FieldIdForName(fieldParameters),
	}
}
