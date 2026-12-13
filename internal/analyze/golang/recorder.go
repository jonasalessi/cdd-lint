package golang

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// recorder keeps what the rules find in the unit being measured, and after
// the last unit what belongs to no unit.
type recorder struct {
	fset        *token.FileSet
	path        string
	occurrences []analyze.Occurrence
	sightings   []analyze.Sighting
	doubts      []analyze.Doubt
}

// count records one occurrence of item over the range of n.
func (r *recorder) count(item config.ItemID, n ast.Node) {
	r.add(r.occurrence(item, n.Pos(), n.End()))
}

// countKeyed records one occurrence of a distinct-key item over n.
func (r *recorder) countKeyed(item config.ItemID, key string, n ast.Node) {
	o := r.occurrence(item, n.Pos(), n.End())
	o.Key = key
	r.add(o)
}

// add records a finished occurrence.
func (r *recorder) add(o analyze.Occurrence) {
	r.occurrences = append(r.occurrences, o)
}

// occurrence builds one point of item over the range [from, to).
func (r *recorder) occurrence(item config.ItemID, from, to token.Pos) analyze.Occurrence {
	start, end := r.fset.Position(from), r.fset.Position(to)
	return analyze.Occurrence{
		Item: item, Path: r.path, Count: 1,
		Line: start.Line, Col: start.Column, EndLine: end.Line, EndCol: end.Column,
	}
}

// sight records that construct appears at pos.
func (r *recorder) sight(construct config.ConstructID, pos token.Pos) {
	at := r.fset.Position(pos)
	r.sightings = append(
		r.sightings,
		analyze.Sighting{Construct: construct, Path: r.path, Line: at.Line, Col: at.Column},
	)
}

// doubt records at pos a construct that the analyzer cannot classify: d
// names the construct, the question and the items, and the recorder places
// it.
func (r *recorder) doubt(d analyze.Doubt, pos token.Pos) {
	at := r.fset.Position(pos)
	d.Path, d.Line, d.Col = r.path, at.Line, at.Column
	r.doubts = append(r.doubts, d)
}

// drain moves what was recorded for the unit just measured into u, the
// occurrences in source order, and starts the next unit empty.
func (r *recorder) drain(u *analyze.Unit) {
	slices.SortStableFunc(r.occurrences, bySpan)
	u.Occurrences, u.Sightings, u.Doubts = r.occurrences, r.sightings, r.doubts
	r.occurrences, r.sightings, r.doubts = nil, nil, nil
}

// bySpan orders occurrences by where they start.
func bySpan(a, b analyze.Occurrence) int {
	return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
}
