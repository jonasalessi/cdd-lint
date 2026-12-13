package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// variables counts local_variable: one per name a var, a const, a struct
// field, a short variable declaration or a `range` introduces. The blank
// identifier and the guard of a type switch name nothing a reader holds in
// mind, and a `:=` that assigns to a name already in scope declares nothing.
type variables struct {
	rec    *recorder
	guards map[ast.Node]bool
}

// newVariables returns the variable rule of one unit.
func newVariables(rec *recorder) *variables {
	return &variables{rec: rec, guards: map[ast.Node]bool{}}
}

// visit counts the names n declares.
func (v *variables) visit(n ast.Node, _ ancestry) {
	switch n := n.(type) {
	case *ast.StructType:
		v.countFields(n.Fields)
	case *ast.ValueSpec:
		v.countNames(n.Names)
	case *ast.TypeSwitchStmt:
		v.guards[n.Assign] = true
	case *ast.AssignStmt:
		v.countDefine(n)
	case *ast.RangeStmt:
		v.countRange(n)
	}
}

// countFields counts the named fields of a struct.
func (v *variables) countFields(fields *ast.FieldList) {
	for _, field := range fields.List {
		v.countNames(field.Names)
	}
}

// countNames counts each name but the blank one.
func (v *variables) countNames(names []*ast.Ident) {
	for _, name := range nonBlank(names) {
		v.rec.count(config.ItemLocalVariable, name)
	}
}

// countDefine counts the new names of a short variable declaration. The
// resolver leaves the Decl of a reused name on the statement that first
// declared it, so only new names count.
func (v *variables) countDefine(n *ast.AssignStmt) {
	if n.Tok != token.DEFINE || v.guards[n] {
		return
	}
	for _, name := range identsOf(n.Lhs) {
		if declares(name, n) {
			v.rec.count(config.ItemLocalVariable, name)
		}
	}
}

// declares reports whether stmt introduces name.
func declares(name *ast.Ident, stmt ast.Stmt) bool {
	return !isBlank(name) && name.Obj != nil && name.Obj.Decl == stmt
}

// countRange counts the names a `for … range` with `:=` introduces.
func (v *variables) countRange(n *ast.RangeStmt) {
	if n.Tok != token.DEFINE {
		return
	}
	v.countNames(identsOf([]ast.Expr{n.Key, n.Value}))
}

// isBlank reports whether an identifier is the blank one.
func isBlank(n *ast.Ident) bool {
	return n.Name == "_"
}
