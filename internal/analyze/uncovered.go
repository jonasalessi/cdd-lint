package analyze

import (
	"cmp"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// uncoveredKey groups the uncovered list: one entry per language,
// construct and reason.
type uncoveredKey struct {
	lang      config.Language
	construct config.ConstructID
	reason    string
}

// uncoveredRules decides what the uncovered list keeps: the constructs the
// configured items of each language cover, and the scoring of a unit
// declared in a file, which settles whether a doubt matters.
type uncoveredRules struct {
	covered map[config.Language]map[config.ConstructID]bool
	scoring func(lang config.Language, path string) unitScoring
}

// uncoveredTally aggregates sightings and doubts into the uncovered list.
type uncoveredTally struct {
	entries map[uncoveredKey]*Uncovered
	rules   uncoveredRules
}

// sighting is one construct seen at one place, with its reason and the
// question of a doubt.
type sighting struct {
	key      uncoveredKey
	at       Location
	question string
}

// add counts one sighting and keeps the earliest example.
func (t *uncoveredTally) add(s sighting) {
	e, ok := t.entries[s.key]
	if !ok {
		e = &Uncovered{Language: s.key.lang, Construct: s.key.construct, Reason: s.key.reason, Example: s.at}
		t.entries[s.key] = e
	}
	e.Count++
	if earlier(s.at, e.Example) {
		e.Example, e.Question = s.at, s.question
	}
	if e.Question == "" {
		e.Question = s.question
	}
}

// earlier orders locations by path, then line.
func earlier(a, b Location) bool {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line)) < 0
}

// uncovered lists the sightings of constructs that no configured item of
// their language covers, plus every doubt whose answer could change the
// ICP: those of the units reported, and those that belong to no unit in
// the files in scope.
func uncovered(
	rules uncoveredRules,
	units []*assembledUnit,
	resolved []resolvedFile,
	scope map[string]bool,
) []Uncovered {
	t := &uncoveredTally{entries: map[uncoveredKey]*Uncovered{}, rules: rules}
	for _, u := range units {
		t.addSeen(seenIn{lang: u.lang, path: u.declFile(), sightings: u.unit.Sightings, doubts: u.unit.Doubts})
	}
	for _, r := range resolved {
		if scope[r.path] {
			t.addSeen(seenIn{lang: r.lang, path: r.path, sightings: r.result.Sightings, doubts: r.result.Doubts})
		}
	}
	return sortedUncovered(t)
}

// coveredConstructs returns, per selected language, the constructs that
// its configured items cover, whatever their applies_to.
func (b resultBuilder) coveredConstructs() map[config.Language]map[config.ConstructID]bool {
	out := map[config.Language]map[config.ConstructID]bool{}
	for id, lp := range b.languages {
		out[id] = lp.rules.spec.Covered(lp.rules.items.Configured())
	}
	return out
}

// seenIn is what one unit or one file saw, with its language and the file
// a position without a path is in.
type seenIn struct {
	lang      config.Language
	path      string
	sightings []Sighting
	doubts    []Doubt
}

// addSeen counts the sightings no configured item covers and the doubts
// that matter for the unit or file they were seen in.
func (t *uncoveredTally) addSeen(s seenIn) {
	scoring := t.rules.scoring(s.lang, s.path)
	for _, st := range s.sightings {
		if !t.rules.covered[s.lang][st.Construct] {
			key := uncoveredKey{lang: s.lang, construct: st.Construct, reason: ReasonNotCovered}
			t.add(sighting{key: key, at: Location{Path: pathOr(st.Path, s.path), Line: st.Line}})
		}
	}
	for _, d := range s.doubts {
		if mootDoubt(d, scoring) {
			continue
		}
		key := uncoveredKey{lang: s.lang, construct: d.Construct, reason: ReasonDoubt}
		t.add(sighting{key: key, at: Location{Path: pathOr(d.Path, s.path), Line: d.Line}, question: d.Question})
	}
}

// pathOr returns path, or fallback when path is empty.
func pathOr(path, fallback string) string {
	if path == "" {
		return fallback
	}
	return path
}

// sortedUncovered orders the list by language, then the constructs no item
// covers before the doubts, then construct.
func sortedUncovered(t *uncoveredTally) []Uncovered {
	out := make([]Uncovered, 0, len(t.entries))
	for _, e := range t.entries {
		out = append(out, *e)
	}
	slices.SortFunc(out, func(a, b Uncovered) int {
		return cmp.Or(
			cmp.Compare(a.Language, b.Language),
			cmp.Compare(reasonRank(a.Reason), reasonRank(b.Reason)),
			cmp.Compare(a.Construct, b.Construct),
		)
	})
	return out
}

func reasonRank(reason string) int {
	if reason == ReasonNotCovered {
		return 0
	}
	return 1
}
