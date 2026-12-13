package report

import (
	"cmp"
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// record is one listed unit together with its declaration file: the
// console and markdown reports order units across files.
type record struct {
	path string
	unit Unit
}

// groupedRecords splits the listed units by status: the violations, the
// units at their limit, both worst first, and the others in path and
// source order.
func groupedRecords(doc Report) (violations, atLimit, within []record) {
	for _, f := range doc.Files {
		for _, u := range f.Units {
			r := record{path: f.Path, unit: u}
			switch analyze.Status(u.Status) {
			case analyze.StatusViolation:
				violations = append(violations, r)
			case analyze.StatusAtLimit:
				atLimit = append(atLimit, r)
			default:
				within = append(within, r)
			}
		}
	}
	slices.SortStableFunc(violations, worstFirst)
	slices.SortStableFunc(atLimit, worstFirst)
	return violations, atLimit, within
}

// worstFirst orders two records by how far they are above their limit,
// then by total, the widest first; ties are broken by path and line, so
// the report never depends on scheduling order.
func worstFirst(a, b record) int {
	return cmp.Or(
		cmp.Compare(overLimit(b.unit), overLimit(a.unit)),
		cmp.Compare(b.unit.Total, a.unit.Total),
		strings.Compare(a.path, b.path),
		cmp.Compare(a.unit.Line, b.unit.Line),
	)
}

// overLimit is how many ICPs a unit is above its limit.
func overLimit(u Unit) int {
	return u.Total - u.Limit
}
