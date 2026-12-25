package report

import (
	"fmt"
	"io"
	"strings"
)

// The table header of a unit section.
const tableHeader = "| Unit | Kind | Location | Side | ICPs | Limit | Status |\n" +
	"| --- | --- | --- | --- | --- | --- | --- |\n"

// renderMarkdown writes the report as a GitHub-flavored document: the
// violations, the units at their limit and the other listed units, each as
// a table with the breakdown under it, then the uncovered list, the
// warnings and a closing summary.
func renderMarkdown(w io.Writer, doc Report) error {
	doc = escapedForText(doc)
	p := &printer{w: w}
	p.printf("# cdd check\n\nRoot: %s\n", markdownCodeSpan(doc.Root))
	violations, atLimit, within := groupedRecords(doc)
	markdownSection(p, "Violations", violations)
	markdownSection(p, "At limit", atLimit)
	markdownSection(p, "Units", within)
	markdownUncovered(p, doc.Uncovered)
	markdownWarnings(p, "\n## Warnings\n", doc.Warnings)
	markdownFileWarnings(p, doc.Files)
	markdownSummary(p, doc)
	return p.err
}

// markdownSection writes one table of units and their breakdown; an empty
// section is left out.
func markdownSection(p *printer, title string, records []record) {
	if len(records) == 0 {
		return
	}
	p.printf("\n## %s\n\n%s", title, tableHeader)
	for _, r := range records {
		markdownUnit(p, r)
	}
	p.printf("\nItems:\n\n")
	for _, r := range records {
		markdownBreakdown(p, r.unit)
	}
}

// markdownUnit writes one table row.
func markdownUnit(p *printer, r record) {
	u := r.unit
	loc := fmt.Sprintf("%s:%d:%d", escapeCell(r.path), u.Line, u.Col)
	p.printf("| %s | %s | %s | %s | %d | %d | %s |\n",
		markdownCodeSpan(escapeCell(u.Name)), escapeCell(u.Kind), markdownCodeSpan(loc),
		u.Side, u.Total, u.Limit, u.Status)
}

// markdownBreakdown writes one bullet per unit with the items that
// occurred and, when the report explains itself, its occurrences.
func markdownBreakdown(p *printer, u Unit) {
	p.printf("- %s — %s\n", markdownCodeSpan(escapeCell(u.Name)), breakdownText(u.Items))
	for _, o := range u.constructs() {
		p.printf("  - %s\n", markdownCodeSpan(occurrenceText(o)))
	}
}

// breakdownText spells the items that occurred, "none" without any.
func breakdownText(items []Item) string {
	counted := countedItems(items)
	if len(counted) == 0 {
		return itemsNone
	}
	parts := make([]string, len(counted))
	for i, item := range counted {
		parts[i] = itemText(item)
	}
	return strings.Join(parts, ", ")
}

// markdownUncovered lists the constructs no item covers and the doubts.
func markdownUncovered(p *printer, list []Uncovered) {
	if len(list) == 0 {
		return
	}
	p.printf("\n## Uncovered\n\n")
	for _, u := range list {
		p.printf("- %s: %s\n", u.Reason, markdownCodeSpan(uncoveredText(u)))
	}
}

// markdownFileWarnings lists the analyzer's warnings per file.
func markdownFileWarnings(p *printer, files []File) {
	for _, f := range files {
		markdownWarnings(p, fmt.Sprintf("\nWarnings in %s:\n", markdownCodeSpan(escapeCell(f.Path))), f.Warnings)
	}
}

// markdownWarnings writes heading followed by one bullet per warning, and
// nothing at all when there is no warning. A warning quotes project paths, so
// it is fenced whole.
func markdownWarnings(p *printer, heading string, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	p.printf("%s\n", heading)
	for _, warning := range warnings {
		p.printf("- %s\n", markdownCodeSpan(warning))
	}
}

// markdownSummary closes the document with the counts, the elapsed time and,
// when the run was cut short, what that means.
func markdownSummary(p *printer, doc Report) {
	p.printf("\n## Summary\n\n")
	if doc.Partial {
		p.printf("Partial result: the timeout elapsed before every file was analyzed.\n\n")
	}
	if doc.Blocked {
		p.printf("Violations block this run.\n\n")
	} else {
		p.printf("Violations do not block this run.\n\n")
	}
	p.printf("%d units analyzed, %d over limit, %d at limit, elapsed %s.\n",
		doc.Summary.Units, doc.Summary.Violations, doc.Summary.AtLimit, formatElapsed(doc.ElapsedMS))
}

// escapeCell keeps a value inside its table cell: a pipe would end the cell
// early.
func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
