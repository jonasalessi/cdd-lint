package typescript

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// fileFacts is what Collect keeps of one file for Resolve. It holds no
// tree-sitter node: the tree is closed when Collect returns.
type fileFacts struct {
	path      string
	module    *moduleScope
	segments  []segment
	sightings []analyze.Sighting
	doubts    []analyze.Doubt
}

// segment is the code of one top-level statement. A statement that declares
// a top-level type belongs to that type; every other statement is code
// outside types.
type segment struct {
	// owner is the type the statement declares; nil for code outside types.
	owner       *typeOwner
	line, col   int
	occurrences []analyze.Occurrence
	// refs are the module-level names the statement mentions, args the
	// module-level names it passes as call arguments, and parents the
	// module-level names its classes extend. Resolve classifies them.
	refs    []nameRef
	args    []argRef
	parents []nameRef
}

// typeOwner is a top-level type declaration.
type typeOwner struct {
	name string
	kind string
}

// nameRef is one mention of a module-level name. member is set for a
// qualified mention, `ns.Order` or `Plan.Gold`.
type nameRef struct {
	name   string
	member string
	at     treesitter.Span
}

// argRef is a name passed as a call argument that Resolve classifies.
type argRef struct {
	ref nameRef
	// callback is set when the call is a known higher-order call.
	callback bool
	// typeName, when set, is the imported type a local name is annotated
	// with; Resolve tells whether it aliases a function type.
	typeName string
}

// bindingKind says what a name is bound to, as far as the file proves it.
type bindingKind uint8

const (
	// bindingUnknown is a name with no sign of what it holds.
	bindingUnknown bindingKind = iota
	bindingFunction
	// bindingValue is a name that provably holds no function.
	bindingValue
	// bindingType is a class, interface, type alias or enum.
	bindingType
	// bindingSignal is a name annotated as a function: a sign, not a proof.
	bindingSignal
	// bindingNamed is a name annotated with a named type, which may alias a
	// function type.
	bindingNamed
)

// bindingInfo is a binding kind plus, for bindingNamed, the type name.
type bindingInfo struct {
	kind     bindingKind
	typeName string
}

// bound is the binding of kind k with no type name.
func bound(k bindingKind) bindingInfo {
	return bindingInfo{kind: k}
}

// moduleScope holds the module-level names of a file: its imports and its
// top-level declarations.
type moduleScope struct {
	imports  map[string]importBinding
	declared map[string]topDecl
	// order lists the import bindings in source order, so the doubts they
	// raise come out in a stable order.
	order []string
}

// importBinding is one local name an import statement introduces.
type importBinding struct {
	specifier string
	// imported is the exported name, exportDefault for a default import,
	// or namespaceName for `import * as m` and `import m = require()`.
	imported string
	at       treesitter.Span
}

// namespaceName is the imported name of a namespace import.
const namespaceName = "*"

// topDecl is one top-level declaration of the file.
type topDecl struct {
	kind     analyze.DeclKind
	typeKind string
	binding  bindingInfo
	// functionAlias marks a type alias of a function type.
	functionAlias bool
}

// newModuleScope returns an empty module scope.
func newModuleScope() *moduleScope {
	return &moduleScope{imports: map[string]importBinding{}, declared: map[string]topDecl{}}
}

// has reports whether name is a module-level name of the file.
func (m *moduleScope) has(name string) bool {
	_, imported := m.imports[name]
	_, declared := m.declared[name]
	return imported || declared
}

// isDeclared reports whether name is a top-level declaration of the file.
func (m *moduleScope) isDeclared(name string) bool {
	_, ok := m.declared[name]
	return ok
}

// isNamespace reports whether name is bound by a namespace import.
func (m *moduleScope) isNamespace(name string) bool {
	b, ok := m.imports[name]
	return ok && b.imported == namespaceName
}

// isImported reports whether name is bound by an import.
func (m *moduleScope) isImported(name string) bool {
	_, ok := m.imports[name]
	return ok
}

// addImport records an import binding under its local name.
func (m *moduleScope) addImport(local string, b importBinding) {
	if _, seen := m.imports[local]; !seen {
		m.order = append(m.order, local)
	}
	m.imports[local] = b
}

// declare records a top-level declaration. A type wins over a value of the
// same name, which is how a class merged with a namespace reads.
func (m *moduleScope) declare(name string, d topDecl) {
	if prev, ok := m.declared[name]; ok && prev.kind == analyze.DeclType {
		return
	}
	m.declared[name] = d
}
