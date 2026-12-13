package golang

import (
	"fmt"
	"strconv"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// doubtUnresolvedImports reports each internal import whose package has no
// declaration in the project table: its types cannot be told from its
// functions, so nothing named through it is counted.
func (r *fileResolver) doubtUnresolvedImports() {
	for _, spec := range r.names.imports.specs {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !r.src.internal.contains(importPath) || r.rc.Table.HasScope(importPath) {
			continue
		}
		question := fmt.Sprintf(
			"internal import %q has no package in the project: is it excluded or generated?",
			importPath,
		)
		r.rec.doubt(config.ConstructUnresolvedImport, question, spec.Pos())
	}
}
