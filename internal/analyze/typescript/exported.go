package typescript

import (
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// maxReexportDepth bounds a chain of re-exports, so a cycle of barrels
// ends.
const maxReexportDepth = 16

// exportResolver resolves the names project files export, following their
// re-exports into the modules they name.
type exportResolver struct {
	table   *analyze.Table
	modules *moduleResolver
}

// importSymbol resolves an import binding of the file at from.
func (r *exportResolver) importSymbol(from string, b importBinding) symbol {
	return r.symbolIn(r.locate(from, b.specifier), b.imported, 0)
}

// locate returns where spec leads from the file from.
func (r *exportResolver) locate(from, spec string) location {
	scope, origin := r.modules.locate(from, spec)
	return location{spec: spec, scope: scope, origin: origin}
}

// symbolIn resolves the exported name of a located module.
func (r *exportResolver) symbolIn(m location, name string, depth int) symbol {
	switch m.origin {
	case originProject:
		return r.exported(m.scope, name, depth)
	case originThirdParty, originStdlib:
		return externalSymbol(m.origin, m.spec, name)
	case originMissing:
		return symbol{kind: symUnresolved}
	default:
		return symbol{}
	}
}

// exported resolves the name scope exports: a declaration of its own, a
// named re-export, or a name one of its `export *` modules exports. The
// name namespaceName is the module itself.
func (r *exportResolver) exported(scope, name string, depth int) symbol {
	if name == namespaceName {
		return symbol{kind: symNamespace, scope: scope}
	}
	if depth > maxReexportDepth {
		return symbol{kind: symUnresolved}
	}
	if s, ok := r.declared(scope, name, depth); ok {
		return s
	}
	if name != exportDefault {
		if s, ok := r.starExported(scope, name, depth); ok {
			return s
		}
	}
	return symbol{kind: symUnresolved}
}

// declared resolves name through the entries scope has for it. A type wins
// over a value of the same name, as it does inside the file.
func (r *exportResolver) declared(scope, name string, depth int) (symbol, bool) {
	entries := r.table.Lookup(scope, name)
	if i := slices.IndexFunc(entries, isTypeDeclaration); i >= 0 {
		return symbolOfDecl(entries[i]), true
	}
	for _, d := range entries {
		if d.Kind != analyze.DeclReexport {
			return symbolOfDecl(d), true
		}
		if s := r.followReexport(scope, d.Ref, depth); s.kind != symUnresolved {
			return s, true
		}
	}
	return symbol{}, false
}

// starExported looks name up in every `export *` module of scope. A
// project declaration wins over a third-party or built-in name, whatever
// the order of the re-exports.
func (r *exportResolver) starExported(scope, name string, depth int) (symbol, bool) {
	var external symbol
	for _, d := range r.table.Lookup(scope, namespaceName) {
		spec, _ := parseReexportRef(d.Ref)
		s := r.symbolIn(r.locate(scope, spec), name, depth+1)
		if s.isProject() {
			return s, true
		}
		if s.kind == symExternal && external.kind == symNone {
			external = s
		}
	}
	return external, external.kind == symExternal
}

// followReexport resolves the target of one re-export entry of scope. An
// empty specifier is scope itself.
func (r *exportResolver) followReexport(scope, ref string, depth int) symbol {
	spec, name := parseReexportRef(ref)
	if spec == "" {
		return r.exported(scope, name, depth+1)
	}
	return r.symbolIn(r.locate(scope, spec), name, depth+1)
}

// isTypeDeclaration reports whether d declares a type.
func isTypeDeclaration(d analyze.Declaration) bool {
	return d.Kind == analyze.DeclType
}
