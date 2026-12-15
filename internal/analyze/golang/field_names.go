package golang

import (
	"go/ast"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// fieldDeclarations lists the fields of the structs a type declares, each as
// "<Type>.<field>", so that a file can tell a field of the package from a
// method.
func fieldDeclarations(spec *ast.TypeSpec, scope string) []analyze.Declaration {
	var out []analyze.Declaration
	for _, field := range structFieldNames(spec.Type) {
		out = append(out, analyze.Declaration{Scope: scope, Name: methodKey(spec.Name.Name, field), Kind: declField})
	}
	return out
}

// packageFieldNames returns the names of the fields that the structs of the
// package declare: those of its types, from the project table, and those
// of every struct of the file.
func packageFieldNames(n *names) map[string]bool {
	out := map[string]bool{}
	for _, d := range n.table.InScope(n.scope) {
		if _, field, ok := strings.Cut(d.Name, "."); ok && d.Kind == declField {
			out[field] = true
		}
	}
	for _, field := range structFieldNames(n.file) {
		out[field] = true
	}
	return out
}

// structFieldNames returns the field names of every struct under root.
func structFieldNames(root ast.Node) []string {
	var out []string
	ast.Inspect(root, func(n ast.Node) bool {
		if s, ok := n.(*ast.StructType); ok {
			for _, field := range s.Fields.List {
				out = append(out, fieldNamesOf(field)...)
			}
		}
		return true
	})
	return out
}

// fieldNamesOf returns the names one field declares. An embedded field is
// named after its type.
func fieldNamesOf(field *ast.Field) []string {
	if field.Names == nil {
		return []string{embeddedName(field.Type)}
	}
	var out []string
	for _, name := range nonBlank(field.Names) {
		out = append(out, name.Name)
	}
	return out
}

// embeddedName is the field name of an embedded type, "" when it holds no
// name.
func embeddedName(t ast.Expr) string {
	switch e := baseType(t).(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}
	return ""
}
