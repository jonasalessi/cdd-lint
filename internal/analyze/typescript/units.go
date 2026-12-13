package typescript

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// outsideTypesSuffix names the unit of the code outside types of a file.
const outsideTypesSuffix = " (outside types)"

// groupUnits groups the statements of a file into units: one per file in
// file mode; in type mode one per top-level type, statements of the same
// name merged, plus one for the code outside types when there is any.
func groupUnits(path string, mode config.UnitMode, segments []segment) []analyze.Unit {
	if mode == config.UnitFile {
		return []analyze.Unit{fileUnit(path, segments)}
	}
	return typeUnits(path, segments)
}

// fileUnit is the one unit of a file in file mode.
func fileUnit(path string, segments []segment) analyze.Unit {
	u := analyze.Unit{Name: path, Kind: analyze.UnitKindFile, Line: 1, Col: 1}
	for i := range segments {
		u.Occurrences = append(u.Occurrences, segments[i].occurrences...)
	}
	treesitter.SortOccurrences(u.Occurrences)
	return u
}

// typeUnits builds the units of type mode in the order their first
// statement appears.
func typeUnits(path string, segments []segment) []analyze.Unit {
	g := unitGrouper{path: path, index: map[string]int{}}
	for i := range segments {
		g.add(&segments[i])
	}
	for i := range g.units {
		treesitter.SortOccurrences(g.units[i].Occurrences)
	}
	return g.units
}

// unitGrouper merges the statements of one unit name into one unit.
type unitGrouper struct {
	path  string
	units []analyze.Unit
	index map[string]int
}

// add appends the occurrences of seg to its unit, starting the unit at its
// first statement.
func (g *unitGrouper) add(seg *segment) {
	name := unitNameOf(g.path, seg)
	at, ok := g.index[name]
	if !ok {
		at = len(g.units)
		g.index[name] = at
		g.units = append(g.units, newTypeModeUnit(g.path, seg))
	}
	g.units[at].Occurrences = append(g.units[at].Occurrences, seg.occurrences...)
}

// unitNameOf is the name of the unit a statement belongs to in type mode.
func unitNameOf(path string, seg *segment) string {
	if seg.owner == nil {
		return path + outsideTypesSuffix
	}
	return seg.owner.name
}

// newTypeModeUnit starts the unit of a statement in type mode.
func newTypeModeUnit(path string, seg *segment) analyze.Unit {
	u := analyze.Unit{Name: unitNameOf(path, seg), Line: seg.line, Col: seg.col}
	if seg.owner == nil {
		u.Kind = analyze.UnitKindOutsideTypes
		return u
	}
	u.Kind = seg.owner.kind
	u.Key = analyze.UnitKey{Scope: path, Name: seg.owner.name}
	return u
}
