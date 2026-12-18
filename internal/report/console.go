package report

import (
	"fmt"
	"io"
	"strings"
)

// The words the console report opens a line with. The format is key-value
// text: one fact per line, no marker, no table and no color, so the reader
// — usually a coding agent — can split a line on spaces and on "=".
const (
	statusPass = "PASS"
	statusWarn = "WARN"
	statusFail = "FAIL"
)

// renderConsole writes the key-value report: the verdict on the first line,
// the run's warnings under it, then one record per listed unit — the
// violations, then the units at their limit, worst first, then the others —
// then the uncovered list and last what could not be measured.
func renderConsole(w io.Writer, doc Report) error {
	doc = escapedForConsole(doc)
	p := &printer{w: w}
	consoleHeadline(p, doc)
	for _, warning := range doc.Warnings {
		p.printf("warning: %s\n", warning)
	}
	violations, atLimit, within := groupedRecords(doc)
	for _, group := range [][]record{violations, atLimit, within} {
		for _, r := range group {
			consoleUnit(p, r)
		}
	}
	consoleUncovered(p, doc.Uncovered)
	consoleWarnings(p, doc)
	return p.err
}

// consoleHeadline writes the verdict: PASS means no violations, WARN means
// violations do not block, and FAIL means violations block. Counts are for
// the whole run even when the listing below is filtered.
func consoleHeadline(p *printer, doc Report) {
	p.printf("cdd check: %s violations=%d at_limit=%d units=%d blocked=%t root=%s elapsed=%s",
		headlineStatus(doc), doc.Summary.Violations, doc.Summary.AtLimit, doc.Summary.Units,
		doc.Blocked, doc.Root, formatElapsed(doc.ElapsedMS))
	if doc.Partial {
		p.printf(" partial=true")
	}
	p.printf("\n")
}

func headlineStatus(doc Report) string {
	switch {
	case doc.Summary.Violations == 0:
		return statusPass
	case doc.Blocked:
		return statusFail
	default:
		return statusWarn
	}
}

// consoleUnit writes one record: its status, where the unit is and what it
// scored, its files when it spans several, the breakdown and, when the
// report explains itself, one "icp" line per occurrence. A blank line opens
// the record.
func consoleUnit(p *printer, r record) {
	u := r.unit
	gap := ""
	if over := overLimit(u); over > 0 {
		gap = fmt.Sprintf(" over=%d", over)
	}
	p.printf("\n%s: %s:%d:%d %s %s icp=%d limit=%d%s side=%s\n",
		u.Status, r.path, u.Line, u.Col, u.Kind, u.Name, u.Total, u.Limit, gap, u.Side)
	if len(u.Files) > 1 {
		p.printf("  files: %s\n", strings.Join(u.Files, " "))
	}
	p.printf("  items: %s\n", consoleItems(u.Items))
	for _, o := range u.constructs() {
		p.printf("  icp: %s\n", occurrenceText(o))
	}
}

// consoleItems spells the items that occurred as id=count×points=subtotal,
// in canonical order; a unit that counted nothing reads "none".
func consoleItems(items []Item) string {
	counted := countedItems(items)
	if len(counted) == 0 {
		return itemsNone
	}
	parts := make([]string, len(counted))
	for i, item := range counted {
		parts[i] = fmt.Sprintf("%s=%dx%d=%d", item.ID, item.Count, item.Points, item.Subtotal)
	}
	return strings.Join(parts, " ")
}

// consoleUncovered writes one line per uncovered construct and doubt.
func consoleUncovered(p *printer, list []Uncovered) {
	if len(list) > 0 {
		p.printf("\n")
	}
	for _, u := range list {
		p.printf("%s: %s\n", u.Reason, uncoveredText(u))
	}
}

// consoleWarnings closes the report with what the analyzer could not
// measure, in the document's path order.
func consoleWarnings(p *printer, doc Report) {
	opened := false
	for _, f := range doc.Files {
		for _, warning := range f.Warnings {
			if !opened {
				p.printf("\n")
				opened = true
			}
			p.printf("warning: %s: %s\n", f.Path, warning)
		}
	}
}
