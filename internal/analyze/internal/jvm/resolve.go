package jvm

import (
	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// Resolve turns the facts of one fully collected Java or Kotlin file into
// units, resolving its names against the project table. Facts without a
// File, such as those of a file that does not parse, have no units.
func Resolve(facts analyze.Facts, rc analyze.ResolveContext, p Platform) analyze.FileResult {
	f, ok := facts.Private.(*File)
	if !ok {
		return analyze.FileResult{}
	}
	fs := newFileScope(f, rc.Table, p)
	doubts, sightings := importAudit{fs}.facts(f, facts.Path)
	res := analyze.FileResult{Doubts: append(doubts, f.Doubts...), Sightings: append(sightings, f.Sightings...)}
	for _, g := range groups(f, facts.Path, rc.Mode) {
		unit, seen := newMeasurer(fs, facts.Path, g).measure()
		res.Units = append(res.Units, unit)
		res.Sightings = append(res.Sightings, seen...)
	}
	return res
}
