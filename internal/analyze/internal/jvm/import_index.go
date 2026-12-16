package jvm

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// importIndex holds the type imports of one file: the path each single-type
// import binds, by the name it binds, and the packages and types whose
// members are imported on demand.
type importIndex struct {
	single   map[string]string
	onDemand []string
}

// indexImports indexes the type imports among imports, asking table which
// single imports name a type. It stops once ctx ends.
func indexImports(ctx context.Context, imports []Import, table *analyze.Table) importIndex {
	ix := importIndex{single: map[string]string{}}
	for _, imp := range imports {
		switch {
		case ctx.Err() != nil:
			return ix
		case imp.OnDemand:
			ix.onDemand = append(ix.onDemand, imp.Path)
		case bindsType(imp, table):
			ix.single[imp.Binding] = imp.Path
		}
	}
	return ix
}

// bindsType reports whether a single import binds a type. A path through a
// project type names a type only when the table records it as a nested
// type; anything else below the type is a member, imported by a static
// import or a Kotlin import alike. Outside the project, a static import
// brings in a member.
func bindsType(imp Import, table *analyze.Table) bool {
	if t := lookupPath(table, imp.Path); t.kind == targetProjectType {
		return !t.member
	}
	return !imp.Static
}
