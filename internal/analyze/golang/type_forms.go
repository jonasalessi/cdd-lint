package golang

import "go/ast"

// typeForm is what the syntax tells of the underlying type of a type
// declaration. The project table keeps it in the Ref of each type, so a file
// can read the form of a type that another file declares.
type typeForm string

// The forms of a type. A type defined from another named type has no form
// the syntax can tell.
const (
	formUnknown   typeForm = ""
	formInterface typeForm = "interface"
	formFunc      typeForm = "func"
	// formStruct is a struct that embeds nothing, so its selectors are its
	// own fields and the methods of its type.
	formStruct typeForm = "struct"
	// formEmbedding is a struct with an embedded field, which promotes the
	// fields and methods of another type.
	formEmbedding typeForm = "embedding struct"
	// formOther is any other type that is not an interface: a pointer, an
	// array, a slice, a map, a channel or a predeclared basic type.
	formOther typeForm = "other"
)

// predeclaredForms are the forms of the predeclared type names.
var predeclaredForms = map[string]typeForm{
	"any": formInterface, "comparable": formInterface, errorType: formInterface,
	"bool": formOther, "string": formOther, "byte": formOther, "rune": formOther, "uintptr": formOther,
	"int": formOther, "int8": formOther, "int16": formOther, "int32": formOther, "int64": formOther,
	"uint": formOther, "uint8": formOther, "uint16": formOther, "uint32": formOther, "uint64": formOther,
	"float32": formOther, "float64": formOther, "complex64": formOther, "complex128": formOther,
}

// syntacticForm returns the form of a type expression as the syntax alone
// tells it. A name counts as the predeclared type it spells.
func syntacticForm(expr ast.Expr) typeForm {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		return syntacticForm(t.X)
	case *ast.Ident:
		return predeclaredForms[t.Name]
	case *ast.StructType:
		return structForm(t)
	case *ast.InterfaceType:
		return formInterface
	case *ast.FuncType:
		return formFunc
	case *ast.StarExpr, *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.Ellipsis:
		return formOther
	}
	return formUnknown
}

// structForm tells a struct that embeds a field from one that does not.
func structForm(s *ast.StructType) typeForm {
	for _, field := range s.Fields.List {
		if field.Names == nil {
			return formEmbedding
		}
	}
	return formStruct
}

// isConcrete reports whether a form is known not to be an interface.
func isConcrete(form typeForm) bool {
	return form != formUnknown && form != formInterface
}
