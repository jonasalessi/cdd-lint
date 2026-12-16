package typescript

import (
	"context"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// exportResolver resolves the names project files export, following their
// re-exports into the modules they name. It serves one Resolve.
type exportResolver struct {
	table   *analyze.Table
	modules *moduleResolver
	memo    *exportMemo
	stars   *starModules
}

// newExportResolver returns a resolver over the project table that stops
// following re-exports once ctx ends.
func newExportResolver(ctx context.Context, table *analyze.Table, modules *moduleResolver) *exportResolver {
	return &exportResolver{
		table: table, modules: modules,
		memo:  newExportMemo(ctx, maxExportSteps),
		stars: &starModules{table: table, modules: modules, byScope: map[string][]location{}},
	}
}

// importSymbol resolves an import binding of the file at from.
func (r *exportResolver) importSymbol(from string, b importBinding) symbol {
	return r.symbolIn(r.modules.location(from, b.specifier), b.imported)
}

// symbolIn resolves the exported name of a located module. A name outside
// the project spends a step of the memo too.
func (r *exportResolver) symbolIn(m location, name string) symbol {
	if m.origin == originProject {
		return r.exported(m.scope, name)
	}
	return r.memo.charge(symbolOutsideProject(m, name))
}

// exported resolves the name scope exports. The name namespaceName is the
// module itself.
func (r *exportResolver) exported(scope, name string) symbol {
	if name == namespaceName {
		return symbol{kind: symNamespace, scope: scope}
	}
	return r.memo.resolve(exportKey{scope: scope, name: name}, func() symbol {
		return r.lookupExport(scope, name)
	})
}

// lookupExport resolves name in scope without the memo: a declaration of
// its own, a named re-export, or a name one of its `export *` modules
// exports.
func (r *exportResolver) lookupExport(scope, name string) symbol {
	if s, ok := r.declared(scope, name); ok {
		return s
	}
	if name != exportDefault {
		if s, ok := r.starExported(scope, name); ok {
			return s
		}
	}
	return symbol{kind: symUnresolved}
}

// declared resolves name through the entries scope has for it. A type wins
// over a value of the same name, as it does inside the file.
func (r *exportResolver) declared(scope, name string) (symbol, bool) {
	entries := r.table.Lookup(scope, name)
	if i := slices.IndexFunc(entries, isTypeDeclaration); i >= 0 {
		return symbolOfDecl(entries[i]), true
	}
	for _, d := range entries {
		if d.Kind != analyze.DeclReexport {
			return symbolOfDecl(d), true
		}
		if s := r.followReexport(scope, d.Ref); s.kind != symUnresolved {
			return s, true
		}
	}
	return symbol{}, false
}

// starExported looks name up in every `export *` module of scope. A
// project declaration wins over a third-party or built-in name, whatever
// the order of the re-exports.
func (r *exportResolver) starExported(scope, name string) (symbol, bool) {
	var external symbol
	for _, m := range r.stars.of(scope) {
		s := r.symbolIn(m, name)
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
func (r *exportResolver) followReexport(scope, ref string) symbol {
	spec, name := parseReexportRef(ref)
	if spec == "" {
		return r.exported(scope, name)
	}
	return r.symbolIn(r.modules.location(scope, spec), name)
}

// isTypeDeclaration reports whether d declares a type.
func isTypeDeclaration(d analyze.Declaration) bool {
	return d.Kind == analyze.DeclType
}
