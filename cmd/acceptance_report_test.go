package cmd

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// replaceOnce replaces the single occurrence of old in s and fails otherwise.
func replaceOnce(t *testing.T, s, old, replacement string) string {
	t.Helper()
	require.Equal(t, 1, strings.Count(s, old), "expected one %q in:\n%s", old, s)
	return strings.Replace(s, old, replacement, 1)
}

// joinWarnings is every warning of the report as one string.
func joinWarnings(r acceptanceReport) string {
	return strings.Join(r.Warnings, "\n")
}

func TestAcceptanceUnitAtTheLimitIsAnObservation(t *testing.T) { // US-77, US-86
	run := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 4},
		map[string]string{"src/a.ts": fourBranches},
	)
	assert.Equal(t, "at_limit", run.unit(t, "src/a.ts").Status)
	assert.Equal(t, 0, run.code, "a unit at the limit never fails the run")
	assert.False(t, run.report.Blocked)
}

func TestAcceptanceViolationBlocksTheRun(t *testing.T) { // US-86
	run := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 3},
		map[string]string{"src/a.ts": fourBranches},
	)
	assert.Equal(t, "violation", run.unit(t, "src/a.ts").Status)
	assert.Equal(t, 1, run.code)
	assert.True(t, run.report.Blocked)
}

func TestAcceptanceUncoveredConstructsCountEveryUnit(t *testing.T) { // US-78, US-80
	items := allItemsAt(acceptanceTS, "1")
	delete(items, "loop")
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file", items: items}, map[string]string{
		"src/a.ts": "export function f() { for (;;) { break; } }\n",
		"src/b.ts": "export function g() { while (false) {} }\n",
	})
	entry, ok := run.report.uncovered("loop")
	require.True(t, ok)
	assert.Equal(t, "not_covered", entry.Reason)
	assert.Equal(t, 2, entry.Count)
	assert.Equal(t, "src/a.ts", entry.Example.Path)
	assert.Equal(t, 1, entry.Example.Line)
}

func TestAcceptanceCoveredConstructsAreNotListed(t *testing.T) { // US-78
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export function f(xs: number[], o?: { a: number }) { return xs.map((x) => x + (o?.a ?? 0)); }\n",
	})
	for _, construct := range []string{"higher_order_iteration", "optional_chain", "nullish", "function_argument"} {
		_, listed := run.report.uncovered(construct)
		assert.False(t, listed, construct)
	}
}

func TestAcceptanceExplainNamesTheFileOfEachOccurrence(t *testing.T) { // US-83, US-84
	unit := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file"},
		map[string]string{"src/a.ts": fourBranches},
	).unit(t, "src/a.ts")
	require.Len(t, unit.occurrencesOf("conditional_branch"), 4)
	for _, o := range unit.Occurrences {
		assert.Equal(t, "src/a.ts", o.Path)
		assert.Positive(t, o.Line)
	}
	assert.Equal(t, []string{"src/a.ts"}, unit.Files)
}

func TestAcceptanceConsoleListsViolationsThenAtLimitThenUncovered(t *testing.T) { // US-85
	items := allItemsAt(acceptanceTS, "1")
	delete(items, "loop")
	dir := acceptanceProject(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", items: items, limit: 4},
		map[string]string{
			"src/at.ts":   fourBranches,
			"src/over.ts": fourBranches + "export const g = (a: boolean) => (a ? 1 : 2);\n",
			"src/loop.ts": "export function l() { while (false) {} }\n",
		},
	)
	stdout, _, code := runCdd(t, dir, "check")
	assert.Equal(t, 1, code)
	over := strings.Index(stdout, "src/over.ts")
	at := strings.Index(stdout, "src/at.ts")
	uncovered := strings.Index(stdout, "not_covered:")
	require.True(t, over >= 0 && at >= 0 && uncovered >= 0, "stdout:\n%s", stdout)
	assert.Less(t, over, at, "violations come before at-limit units")
	assert.Less(t, at, uncovered, "the uncovered list comes last")
	assert.Contains(t, stdout[uncovered:], "loop")
}

func TestAcceptanceMarkdownAndXMLCarryTheNewFields(t *testing.T) { // US-84
	dir := acceptanceProject(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", limit: 4},
		map[string]string{"src/a.ts": fourBranches},
	)
	for _, format := range []string{"markdown", "xml"} {
		stdout, stderr, code := runCdd(t, dir, "check", "--all", "--format", format)
		assert.Equal(t, 0, code, "stderr: %s", stderr)
		assert.Contains(t, stdout, "at_limit", format)
	}
}
