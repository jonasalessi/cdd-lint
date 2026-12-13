package golang

import (
	"fmt"
	"go/ast"
	"strconv"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// doubtUnresolvedImports reports each internal import whose package has no
// declaration in the project table: its types cannot be told from its
// functions, so nothing named through it is counted. A blank import names
// nothing, so it raises no doubt.
func (r *fileResolver) doubtUnresolvedImports() {
	for _, spec := range r.names.imports.specs {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil || isBlankImport(spec) || !r.unresolvedInternal(importPath) {
			continue
		}
		r.rec.doubt(unresolvedImportDoubt(importPath), spec.Pos())
	}
}

// unresolvedImportDoubt asks the team about an internal import without a
// package in the project. The names it gives count nothing now, and its
// types would be contextual_coupling.
func unresolvedImportDoubt(importPath string) analyze.Doubt {
	return analyze.Doubt{
		Construct: config.ConstructUnresolvedImport,
		Question: fmt.Sprintf(
			"internal import %q has no package in the project: is it excluded or generated?",
			importPath,
		),
		Instead: config.ItemContextualCoupling,
	}
}

// unresolvedInternal reports whether importPath is internal to the project
// and has no package in the project table.
func (r *fileResolver) unresolvedInternal(importPath string) bool {
	return r.src.internal.contains(importPath) && !r.rc.Table.HasScope(importPath)
}

// isBlankImport reports whether spec imports a package for its side effects
// only: `import _ "path"`.
func isBlankImport(spec *ast.ImportSpec) bool {
	return spec.Name != nil && spec.Name.Name == "_"
}
