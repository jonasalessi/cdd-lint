package typescript

import (
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// symbolKind is what a module-level name resolves to.
type symbolKind uint8

const (
	// symNone is a name the analyzer knows nothing about, such as an import
	// of an asset.
	symNone symbolKind = iota
	symType
	symFunction
	symConstant
	symNamespace
	// symExternal is a name imported from a third-party package or a
	// Node.js built-in.
	symExternal
	// symUnresolved is an internal import no project declaration answers.
	symUnresolved
)

// symbol is the resolved meaning of a module-level name.
type symbol struct {
	kind symbolKind
	// scope and name locate a project declaration; scope alone a namespace.
	scope, name string
	typeKind    string
	binding     bindingInfo
	// functionAlias marks a type alias of a function type.
	functionAlias bool
	// item and key classify an external name.
	item config.ItemID
	key  string
}

// isProject reports whether s is a project declaration or module.
func (s symbol) isProject() bool {
	switch s.kind {
	case symType, symFunction, symConstant, symNamespace:
		return true
	default:
		return false
	}
}

// typeKey is the identity of a project type: its file and its name.
func (s symbol) typeKey() string {
	return s.scope + refSeparator + s.name
}

// symbolOfTop is the symbol of a top-level declaration of path.
func symbolOfTop(path, name string, d topDecl) symbol {
	return symbol{
		kind: symbolKindOf(d.kind), scope: path, name: name,
		typeKind: d.typeKind, binding: d.binding, functionAlias: d.functionAlias,
	}
}

// symbolOfDecl is the symbol of a table entry that is not a re-export.
func symbolOfDecl(d analyze.Declaration) symbol {
	s := symbol{kind: symbolKindOf(d.Kind), scope: d.Scope, name: d.Name}
	switch d.Kind {
	case analyze.DeclType:
		s.typeKind, s.binding, s.functionAlias = typeKindOfRef(d.Ref), bound(bindingType), d.Ref == functionAliasRef
	case analyze.DeclFunction:
		s.binding = bound(bindingFunction)
	case analyze.DeclConstant:
		s.binding = bound(constantBinding(d.Ref))
	}
	return s
}

// typeKindOfRef reads back the type kind declRef wrote.
func typeKindOfRef(ref string) string {
	if ref == functionAliasRef {
		return unitAlias
	}
	return ref
}

// constantBinding reads back what declRef wrote for a constant.
func constantBinding(ref string) bindingKind {
	if ref == constValueRef {
		return bindingValue
	}
	return bindingUnknown
}

// symbolKindOf maps the kind of a declaration that is not a re-export onto
// a symbol kind: a type, a function, or else a constant.
func symbolKindOf(k analyze.DeclKind) symbolKind {
	switch k {
	case analyze.DeclType:
		return symType
	case analyze.DeclFunction:
		return symFunction
	default:
		return symConstant
	}
}

// symbolOutsideProject is what name means in a module that is not a
// project file: a third-party or built-in name, an internal import no file
// answers, or nothing for an asset.
func symbolOutsideProject(m location, name string) symbol {
	switch m.origin {
	case originThirdParty, originStdlib:
		return externalSymbol(m.origin, m.spec, name)
	case originMissing:
		return symbol{kind: symUnresolved}
	default:
		return symbol{}
	}
}

// externalSymbol is a name imported from outside the project, keyed by its
// module and its exported name. "node:fs" and "fs" are the same module.
func externalSymbol(origin moduleOrigin, spec, imported string) symbol {
	item := config.ItemFrameworkCoupling
	if origin == originStdlib {
		item = config.ItemStdlibCoupling
	}
	return symbol{kind: symExternal, item: item, key: strings.TrimPrefix(spec, nodePrefix) + refSeparator + imported}
}
