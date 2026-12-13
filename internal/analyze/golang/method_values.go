package golang

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// methodIndex knows the methods the package declares, read from the
// project table, where a method is "<Type>.<Method>".
type methodIndex struct {
	names  *names
	byName map[string]bool
}

// newMethodIndex indexes the method names of the package of n.
func newMethodIndex(n *names) *methodIndex {
	m := &methodIndex{names: n, byName: map[string]bool{}}
	for _, d := range n.table.InScope(n.scope) {
		if _, method, ok := strings.Cut(d.Name, "."); ok && d.Kind == analyze.DeclFunction {
			m.byName[method] = true
		}
	}
	return m
}

// classify tells a method value from a field access. `x.M` is a method value
// when the syntax gives the type of x, or x is the type itself, and that
// type declares M: Go forbids a field and a method of the same name. When the
// type is unknown and the package declares a method M, it is a doubt.
func (m *methodIndex) classify(sel *ast.SelectorExpr) argumentKind {
	method := sel.Sel.Name
	if owner := m.receiverType(sel.X); owner != "" && m.declares(owner, method) {
		return argFunction
	}
	if m.byName[method] {
		return argDoubt
	}
	return argValue
}

// declares reports whether the package declares method on owner.
func (m *methodIndex) declares(owner, method string) bool {
	return len(m.names.table.Lookup(m.names.scope, methodKey(owner, method))) > 0
}

// receiverType returns the package type x is, or is declared with: a type
// name, or a parameter or var whose declaration names the type.
func (m *methodIndex) receiverType(x ast.Expr) string {
	id, ok := x.(*ast.Ident)
	if !ok {
		return ""
	}
	if name := m.packageType(id); name != "" {
		return name
	}
	if id.Obj == nil {
		return ""
	}
	return m.packageType(declaredType(id.Obj.Decl))
}

// packageType returns the name of expr when it names a type of the package.
func (m *methodIndex) packageType(expr ast.Expr) string {
	id, ok := baseType(expr).(*ast.Ident)
	if !ok {
		return ""
	}
	sym := m.names.ident(id)
	if sym.kind != symType || sym.key != qualify(m.names.scope, id.Name) {
		return ""
	}
	return id.Name
}

// declaredType returns the type a parameter or a var is declared with.
func declaredType(decl any) ast.Expr {
	switch d := decl.(type) {
	case *ast.Field:
		return d.Type
	case *ast.ValueSpec:
		return d.Type
	}
	return nil
}

// methodValueDoubt asks the team about a selector argument that may be a
// method value. It counts nothing now, and would be a function_argument.
func methodValueDoubt(arg ast.Expr) analyze.Doubt {
	return analyze.Doubt{
		Construct: config.ConstructFunctionArgument,
		Question: fmt.Sprintf("is %s a method value? The package declares a method of that name, "+
			"but without types the receiver cannot be proven", types.ExprString(arg)),
		Instead: config.ItemFunctionArgument,
	}
}
