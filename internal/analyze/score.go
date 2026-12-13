package analyze

import (
	"cmp"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// unitScoring is what scoring one unit needs: the item settings of its
// declaration file and its side.
type unitScoring struct {
	settings map[config.ItemID]config.ItemSetting
	side     config.Side
}

// counts reports whether an occurrence of id counts for the unit.
func (s unitScoring) counts(id config.ItemID) bool {
	setting, ok := s.settings[id]
	return ok && appliesTo(setting, s.side)
}

// points returns the points of id for the unit.
func (s unitScoring) points(id config.ItemID) int {
	return s.settings[id].Points
}

// value returns what one occurrence of id adds to the unit: its points when
// it counts for the side, else 0. An empty id adds 0.
func (s unitScoring) value(id config.ItemID) int {
	if !s.counts(id) {
		return 0
	}
	return s.points(id)
}

// scoringOf is the scoring of a unit declared in path: the item settings
// of path and its side.
func (b resultBuilder) scoringOf(lang config.Language, path string) unitScoring {
	return unitScoring{settings: b.languages[lang].rules.items.For(path), side: b.sides.Of(path)}
}

// score weighs one assembled unit: side, items of its declaration file,
// the occurrences that count, the breakdown, the total, the limit and the
// status.
func (b resultBuilder) score(u *assembledUnit) UnitReport {
	decl := u.declFile()
	r := b.languages[u.lang].rules
	s := b.scoringOf(u.lang, decl)
	occurrences := countedOccurrences(orderOccurrences(u.unit.Occurrences, u.files), s)
	items := breakdown(occurrences, s)
	report := UnitReport{
		Name: u.unit.Name, Kind: u.unit.Kind, Files: u.files, Line: u.unit.Line, Col: u.unit.Col,
		Side: s.side, Limit: r.limitFor(decl, s.side), Total: total(items), Items: items,
		Occurrences: occurrences,
	}
	report.Status = statusOf(report.Total, report.Limit)
	return report
}

// orderOccurrences sorts occurrences by file, in the order of files, then
// by position.
func orderOccurrences(occurrences []Occurrence, files []string) []Occurrence {
	out := slices.Clone(occurrences)
	slices.SortStableFunc(out, func(a, b Occurrence) int {
		return cmp.Or(
			cmp.Compare(fileRank(files, a.Path), fileRank(files, b.Path)),
			cmp.Compare(a.Path, b.Path),
			cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Col, b.Col),
		)
	})
	return out
}

// fileRank is the position of path in files; an unknown path comes last.
func fileRank(files []string, path string) int {
	if i := slices.Index(files, path); i >= 0 {
		return i
	}
	return len(files)
}

// countedOccurrences keeps the occurrences that count for the unit, with
// the points they add: the item is configured for its side, no configured
// item supersedes it, and a keyed occurrence is the first of its key.
func countedOccurrences(occurrences []Occurrence, s unitScoring) []OccurrenceReport {
	seen := map[keyedItem]bool{}
	var out []OccurrenceReport
	for _, o := range occurrences {
		if !s.counts(o.Item) || superseded(o, s) || duplicateKey(seen, o) {
			continue
		}
		out = append(out, OccurrenceReport{Occurrence: o, Points: o.Count * s.points(o.Item)})
	}
	return out
}

// superseded reports whether an item configured for the unit's file
// replaces o. Its applies_to does not matter: on a side it skips, the
// construct is still its own and counts nothing.
func superseded(o Occurrence, s unitScoring) bool {
	_, configured := s.settings[o.SupersededBy]
	return o.SupersededBy != "" && configured
}

// keyedItem is one distinct key of a distinct-key item.
type keyedItem struct {
	item config.ItemID
	key  string
}

// duplicateKey reports whether a keyed occurrence repeats a key already
// seen, and records the key.
func duplicateKey(seen map[keyedItem]bool, o Occurrence) bool {
	if o.Key == "" {
		return false
	}
	k := keyedItem{item: o.Item, key: o.Key}
	if seen[k] {
		return true
	}
	seen[k] = true
	return false
}

// breakdown lists every item that counts for the unit, in canonical
// order, with its count, points and subtotal. An item that never occurred
// is listed with count 0.
func breakdown(occurrences []OccurrenceReport, s unitScoring) []ItemScore {
	counts := map[config.ItemID]int{}
	for _, o := range occurrences {
		counts[o.Item] += o.Count
	}
	var out []ItemScore
	for _, id := range config.Items() {
		if s.counts(id) {
			points := s.points(id)
			out = append(out, ItemScore{Item: id, Count: counts[id], Points: points, Subtotal: counts[id] * points})
		}
	}
	return out
}

// total is the sum of the subtotals: the unit's ICP.
func total(items []ItemScore) int {
	sum := 0
	for _, i := range items {
		sum += i.Subtotal
	}
	return sum
}
