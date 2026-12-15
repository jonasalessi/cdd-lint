package report

import "github.com/jonasalessi/cdd-lint/internal/analyze"

// The values of the document's filter field: which units the report lists.
// They are not part of the configuration vocabulary, they only tell a reader
// why a unit is missing from the document.
const (
	filterViolations = "violations"
	filterAll        = "all"
)

// Options selects what a report lists.
type Options struct {
	// All lists every unit; the default lists only the units above or at
	// their limit.
	All bool
	// Explain lists every counted construct of each listed unit with its
	// position and score, for editors and plugins. It details whatever All
	// listed; the two filters are independent.
	Explain bool
}

// filterName spells the filter opts stands for.
func filterName(opts Options) string {
	if opts.All {
		return filterAll
	}
	return filterViolations
}

// listedUnits are the units of one file a report lists: every unit when
// opts.All is set, otherwise only the ones above or at their limit. Every format
// lists the same units because every format renders the document this
// filter produced.
func listedUnits(f analyze.FileReport, opts Options) []analyze.UnitReport {
	if opts.All {
		return f.Units
	}
	out := make([]analyze.UnitReport, 0, len(f.Units))
	for _, u := range f.Units {
		if u.Status != analyze.StatusOK {
			out = append(out, u)
		}
	}
	return out
}
