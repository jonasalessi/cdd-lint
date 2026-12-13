package report

import (
	"fmt"
	"strconv"
	"time"
)

// itemsNone stands in for the breakdown of a unit that counted nothing;
// every format spells that the same way.
const itemsNone = "none"

// formatElapsed renders a duration in milliseconds the way Go spells
// durations, e.g. "1.234s".
func formatElapsed(ms int64) string {
	return (time.Duration(ms) * time.Millisecond).String()
}

// itemText spells one breakdown line for a human: "loop 2×3=6".
func itemText(i Item) string {
	return fmt.Sprintf("%s %d×%d=%d", i.ID, i.Count, i.Points, i.Subtotal)
}

// occurrenceText spells one counted construct: its file, the editor range
// it covers, the item it was counted under and what it added to the unit,
// e.g. "src/a.go:12:3-14:4 loop +1".
func occurrenceText(o Occurrence) string {
	return fmt.Sprintf("%s:%d:%d-%d:%d %s +%d", o.Path, o.Line, o.Col, o.EndLine, o.EndCol, o.Item, o.Points)
}

// uncoveredText spells one uncovered entry for a human.
func uncoveredText(u Uncovered) string {
	text := fmt.Sprintf(
		"%s %s count=%d example=%s:%d",
		u.Language,
		u.Construct,
		u.Count,
		u.Example.Path,
		u.Example.Line,
	)
	if u.Question != "" {
		text += " question=" + strconv.Quote(u.Question)
	}
	return text
}

// countedItems are the breakdown lines of the items that occurred.
func countedItems(items []Item) []Item {
	out := make([]Item, 0, len(items))
	for _, i := range items {
		if i.Count > 0 {
			out = append(out, i)
		}
	}
	return out
}
