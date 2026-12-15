package golang

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// methodIndex tells a method value from a field. It reads the methods of
// every project package from the project table, where a method is
// "<Type>.<Method>" in the scope of its package, and knows the method and
// field names of the package of the file.
type methodIndex struct {
	names     *names
	receivers receivers
	methods   map[string]bool
	fields    map[string]bool
}

// newMethodIndex indexes the package of n.
func newMethodIndex(n *names) *methodIndex {
	return &methodIndex{
		names:     n,
		receivers: receivers{names: n, forms: typeForms{names: n}},
		methods:   packageMethodNames(n),
		fields:    packageFieldNames(n),
	}
}

// packageMethodNames returns the names of the methods the package of n
// declares.
func packageMethodNames(n *names) map[string]bool {
	out := map[string]bool{}
	for _, d := range n.table.InScope(n.scope) {
		if _, method, ok := strings.Cut(d.Name, "."); ok && d.Kind == analyze.DeclFunction {
			out[method] = true
		}
	}
	return out
}

// classify tells a method value from a field access by the proven type of
// the receiver. A type outside the project has no project method.
func (m *methodIndex) classify(sel *ast.SelectorExpr) argumentKind {
	switch r := m.receivers.of(sel.X); r.kind {
	case receiverProject:
		return m.onProjectType(r, sel.Sel.Name)
	case receiverOutside:
		return argValue
	}
	return m.onUnknownType(sel.Sel.Name)
}

// onProjectType classifies `x.member` on a value of a project type. A
// method of the type is a function, and so is any selector of an interface.
// The selector of a struct that embeds nothing and lacks the method is one
// of its fields. Go forbids a field and a method of the same name.
func (m *methodIndex) onProjectType(r receiver, member string) argumentKind {
	switch {
	case m.declares(r.key, member), r.form == formInterface:
		return argFunction
	case r.form == formStruct:
		return argValue
	}
	return m.onUnknownType(member)
}

// onUnknownType classifies `x.member` when the type of x is unknown. It is a
// doubt when the package declares a method of that name and none of its
// structs a field of that name.
func (m *methodIndex) onUnknownType(member string) argumentKind {
	if m.methods[member] && !m.fields[member] {
		return argDoubt
	}
	return argValue
}

// declares reports whether the project declares method on the type owner.
func (m *methodIndex) declares(owner analyze.UnitKey, method string) bool {
	for _, d := range m.names.table.Lookup(owner.Scope, methodKey(owner.Name, method)) {
		if d.Kind == analyze.DeclFunction {
			return true
		}
	}
	return false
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
