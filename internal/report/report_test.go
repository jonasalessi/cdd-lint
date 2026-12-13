package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// render is Write into a buffer with the default filter.
func render(t *testing.T, format string, res analyze.RunResult) string {
	t.Helper()
	return renderWith(t, format, res, Options{})
}

func renderWith(t *testing.T, format string, res analyze.RunResult, opts Options) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, Write(&buf, format, res, opts))
	return buf.String()
}

func TestWriteGolden(t *testing.T) {
	for _, format := range config.ReporterFormats() {
		for suffix, tc := range goldenCases() {
			t.Run(format+suffix, func(t *testing.T) {
				got := renderWith(t, format, tc.res, tc.opts)
				path := goldenPath(format, suffix)
				if updateGolden() {
					require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
				}
				want, err := os.ReadFile(path)
				require.NoError(t, err, "run go test ./internal/report -update to create it")
				assert.Equal(t, string(want), got)
			})
		}
	}
}

func TestWriteUnknownFormat(t *testing.T) {
	err := Write(&bytes.Buffer{}, "yaml", fullRun(), Options{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"yaml"`)
}

// errWriter fails every write, so a renderer must surface the failure.
type errWriter struct{}

var errWrite = errors.New("no room left")

func (errWriter) Write([]byte) (int, error) { return 0, errWrite }

func TestWriteReportsWriteErrors(t *testing.T) {
	for _, format := range config.ReporterFormats() {
		opts := Options{All: true, Explain: true}
		assert.ErrorIs(t, Write(errWriter{}, format, fullRun(), opts), errWrite, format)
	}
}

func decodeJSON(t *testing.T, res analyze.RunResult, opts Options) Report {
	t.Helper()
	var doc Report
	require.NoError(t, json.Unmarshal([]byte(renderWith(t, config.FormatJSON, res, opts)), &doc))
	return doc
}

func TestJSONCarriesTheUnitContract(t *testing.T) {
	doc := decodeJSON(t, fullRun(), Options{Explain: true})

	assert.Equal(t, Summary{Units: 4, Violations: 1, AtLimit: 1}, doc.Summary, "the summary counts the run")
	require.Len(t, doc.Files, 1, "the default filter lists violations and at-limit units")
	units := doc.Files[0].Units
	require.Len(t, units, 2)
	over := units[1]
	assert.Equal(t, "CheckoutService", over.Name)
	assert.Equal(t, []string{"src/checkout.ts", "src/checkout.extra.ts"}, over.Files)
	assert.Equal(t, "production", over.Side)
	assert.Equal(t, 9, over.Total)
	assert.Equal(t, 7, over.Limit)
	assert.Equal(t, "violation", over.Status)
	assert.Contains(t, over.Items, Item{ID: "contextual_coupling", Count: 2, Points: 2, Subtotal: 4})
	assert.Contains(t, over.Items, Item{ID: "optional_chaining", Count: 3, Points: 0, Subtotal: 0})
	require.NotNil(t, over.Occurrences)
	assert.Equal(t, Occurrence{Item: "conditional_branch", Path: "src/checkout.extra.ts", Line: 3, Col: 3,
		EndLine: 3, EndCol: 7, Count: 1, Points: 1}, (*over.Occurrences)[2])
	assert.Equal(t, "at_limit", units[0].Status)
}

func TestJSONCarriesTheUncoveredList(t *testing.T) {
	doc := decodeJSON(t, fullRun(), Options{})

	assert.Equal(t, []Uncovered{
		{Language: "typescript", Construct: "decorator", Count: 2,
			Example: Location{Path: "src/checkout.ts", Line: 11}, Reason: "not_covered"},
		{Language: "typescript", Construct: "logical_assignment", Count: 1,
			Example: Location{Path: "src/money.ts", Line: 4}, Reason: "doubt", Question: "Is &&= a logical operator?"},
	}, doc.Uncovered)
}

func TestJSONEmptyListsAreArrays(t *testing.T) {
	out := render(t, config.FormatJSON, partialRun())
	assert.Contains(t, out, `"files": []`)
	assert.Contains(t, out, `"uncovered": []`)
}

func TestJSONOmitsOccurrencesUnlessExplained(t *testing.T) {
	assert.NotContains(t, renderWith(t, config.FormatJSON, fullRun(), Options{All: true}), `"occurrences"`)
	explained := renderWith(t, config.FormatJSON, fullRun(), Options{All: true, Explain: true})
	assert.Contains(t, explained, `"occurrences": []`, "an explained unit that counted nothing says so")
}

func TestFilterAllListsEveryUnit(t *testing.T) {
	doc := newReport(fullRun(), Options{All: true})
	assert.Equal(t, filterAll, doc.Filter)
	assert.Len(t, doc.Files, 3)
	assert.Equal(t, filterViolations, newReport(fullRun(), Options{}).Filter)
}

func TestFilterKeepsAFileForItsWarningAlone(t *testing.T) {
	res := fullRun()
	res.Files[0].Units = []analyze.UnitReport{moneyUnit()}
	doc := newReport(res, Options{})
	require.Len(t, doc.Files, 1)
	assert.Empty(t, doc.Files[0].Units)
	assert.Len(t, doc.Files[0].Warnings, 1)
}

func TestConsoleOrdersViolationsThenAtLimitWorstFirst(t *testing.T) {
	res := fullRun()
	res.Files[2].Units = append(res.Files[2].Units, overUnit("Worse", 12, 9), overUnit("AtTen", 10, 20))
	res.Files[2].Units[2].Status = analyze.StatusAtLimit
	res.Files[2].Units[2].Limit = 10
	res.Files[2].Units[2].Total = 10

	out := renderWith(t, config.FormatConsole, res, Options{All: true})

	assert.Equal(t, []string{
		"Worse", "CheckoutService", "AtTen", "src/checkout.ts (outside types)", "src/money.test.ts", "Money",
	}, consoleNames(out))
}

func overUnit(name string, total, line int) analyze.UnitReport {
	return analyze.UnitReport{Name: name, Kind: "class", Line: line, Col: 1, Files: []string{"src/money.ts"},
		Side: config.SideProduction, Limit: 7, Total: total, Status: analyze.StatusViolation}
}

// recordLine captures the unit name of a console record.
var recordLine = regexp.MustCompile(`(?m)^\w+: \S+ \S+ (.+) icp=`)

// consoleNames lists the unit names of the console records in order.
func consoleNames(out string) []string {
	var names []string
	for _, m := range recordLine.FindAllStringSubmatch(out, -1) {
		names = append(names, m[1])
	}
	return names
}

func TestConsoleShapesARecord(t *testing.T) {
	out := renderWith(t, config.FormatConsole, fullRun(), Options{Explain: true})
	assert.True(t, strings.HasPrefix(out,
		"cdd check: FAIL violations=1 at_limit=1 units=4 blocked=true root=/projects/shop elapsed=1.234s\n"))
	assert.Contains(
		t,
		out,
		"\nviolation: src/checkout.ts:12:1 class CheckoutService icp=9 limit=7 over=2 side=production\n"+
			"  files: src/checkout.ts src/checkout.extra.ts\n"+
			"  items: conditional_branch=4x1=4 logical_operator=1x1=1 optional_chaining=3x0=0 contextual_coupling=2x2=4\n"+
			"  icp: src/checkout.ts:14:5-14:9 conditional_branch +1\n",
	)
	assert.Contains(
		t,
		out,
		"\nat_limit: src/checkout.ts:3:1 outside_types src/checkout.ts (outside types) icp=7 limit=7 side=production\n",
	)
	assert.Contains(t, out, "\nnot_covered: typescript decorator count=2 example=src/checkout.ts:11\n")
	assert.Contains(
		t,
		out,
		"doubt: typescript logical_assignment count=1 example=src/money.ts:4 question=\"Is &&= a logical operator?\"\n",
	)
}

func TestConsoleHeadline(t *testing.T) {
	res := fullRun()
	res.Blocked = false
	assert.Contains(t, render(t, config.FormatConsole, res), "cdd check: WARN ")
	assert.Contains(t, render(t, config.FormatConsole, partialRun()), "cdd check: PASS violations=0 at_limit=0 units=0")
	assert.Contains(t, render(t, config.FormatConsole, partialRun()), " partial=true\n")
}

func TestConsoleItemsWithoutCountsReadNone(t *testing.T) {
	assert.Equal(t, itemsNone, consoleItems([]Item{{ID: "loop", Count: 0, Points: 1}}))
}

func TestMarkdownSectionsFollowTheStatus(t *testing.T) {
	out := renderWith(t, config.FormatMarkdown, fullRun(), Options{All: true})
	violations := strings.Index(out, "\n## Violations\n")
	atLimit := strings.Index(out, "\n## At limit\n")
	units := strings.Index(out, "\n## Units\n")
	uncovered := strings.Index(out, "\n## Uncovered\n")
	assert.True(t, violations < atLimit && atLimit < units && units < uncovered, out)
	assert.Contains(t, out, "| `CheckoutService` | class | `src/checkout.ts:12:1` | production | 9 | 7 | violation |")
	assert.Contains(t, out, "- `CheckoutService` — conditional_branch 4×1=4, logical_operator 1×1=1")
	assert.Contains(t, out, "4 units analyzed, 1 over limit, 1 at limit, elapsed 1.234s.")
}

func TestXMLCarriesTheSameFields(t *testing.T) {
	out := renderWith(t, config.FormatXML, fullRun(), Options{Explain: true})
	assert.Contains(t, out, `side="production" limit="7" total="9" status="violation"`)
	assert.Contains(t, out, `<item id="contextual_coupling" count="2" points="2" subtotal="4"></item>`)
	assert.Contains(t, out, `<construct language="typescript" construct="decorator" count="2" reason="not_covered">`)
	assert.Contains(t, out, `<summary units="4" violations="1" at_limit="1"></summary>`)
}

func TestEscapeCell(t *testing.T) {
	assert.Equal(t, `a\|b`, escapeCell("a|b"))
}

func TestFormatElapsed(t *testing.T) {
	assert.Equal(t, "1.234s", formatElapsed(1234))
	assert.Equal(t, (2 * time.Millisecond).String(), formatElapsed(2))
}

func TestItemAndOccurrenceText(t *testing.T) {
	assert.Equal(t, "loop 2×3=6", itemText(Item{ID: "loop", Count: 2, Points: 3, Subtotal: 6}))
	assert.Equal(t, "a.ts:1:2-3:4 loop +2",
		occurrenceText(Occurrence{Item: "loop", Path: "a.ts", Line: 1, Col: 2, EndLine: 3, EndCol: 4, Points: 2}))
}
