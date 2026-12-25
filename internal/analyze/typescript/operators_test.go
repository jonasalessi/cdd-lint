package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestAndIsOneLogicalOperator(t *testing.T) {
	assert.Equal(
		t,
		1,
		count(measureFile(t, "export const f = (a: boolean, b: boolean) => a && b;\n"), config.ItemLogicalOperator),
	)
}

func TestAndAndIsTwoLogicalOperators(t *testing.T) {
	u := measureFile(t, "export const f = (a: boolean, b: boolean, c: boolean) => a && b && c;\n")
	assert.Equal(t, 2, count(u, config.ItemLogicalOperator))
}

func TestNotAndBitwiseAreNotLogicalOperators(t *testing.T) {
	u := measureFile(t, "export const f = (a: number, b: number) => !(a & b) || 0;\n")
	assert.Equal(t, 1, count(u, config.ItemLogicalOperator))
}

func TestNullishIsOptionalChaining(t *testing.T) {
	u := measureFile(t, "export const f = (a?: number) => a ?? 0;\n")
	assert.Equal(t, 1, count(u, config.ItemOptionalChaining))
	assert.Equal(t, 0, count(u, config.ItemLogicalOperator))
}

func TestOptionalChainsAndNullishAssignmentAreOptionalChaining(t *testing.T) {
	u := measureFile(
		t,
		"export function f(o?: { a?: { b: number } }, d?: number) { let x = o?.a?.b ?? 0; d ??= 1; o?.a?.b.toFixed?.(); return x + d; }\n",
	)
	assert.Equal(t, 7, count(u, config.ItemOptionalChaining))
	assert.Equal(t, 0, count(u, config.ItemConditionalBranch))
}

func TestLogicalAssignmentCountsAsLogicalOperator(t *testing.T) { // TC-L1
	r := measure(
		t,
		config.UnitFile,
		map[string]string{"src/a.ts": "export function f(o: { a?: boolean }, b: boolean) { o.a &&= b; o.a ||= b; }\n"},
	)
	u := r.unit(t, "src/a.ts")
	assert.Equal(t, 2, count(u, config.ItemLogicalOperator))
	occs := occurrencesOf(u, config.ItemLogicalOperator)
	require.Len(t, occs, 2)
	assert.Equal(t, [4]int{1, 57, 1, 60}, [4]int{occs[0].Line, occs[0].Col, occs[0].EndLine, occs[0].EndCol})
	assert.Equal(t, [4]int{1, 68, 1, 71}, [4]int{occs[1].Line, occs[1].Col, occs[1].EndLine, occs[1].EndCol})
	_, listed := r.uncovered(config.ConstructLogicalAssignment)
	assert.False(t, listed)
}

func TestLogicalAssignmentIsNotCoveredWhenLogicalOperatorOmitted(t *testing.T) { // TC-L2
	cfgYAML := "version: 2\nproject_type: greenfield\nunits:\n  typescript: file\n" +
		"items:\n  typescript:\n    \".*\":\n      loop: 1\n" +
		"icp-limits:\n  typescript:\n    \".*\": 100\n" +
		"enforcement: {block_on_ci: true, legacy_mode: strict_all}\ntimeout: 30s\n" +
		"reporter: {format: console, outputFile: null}\n" +
		"internal_coupling: {auto_detect: true, packages: []}\ninclude: []\nexclude: []\n"
	r := measureWith(
		t,
		cfgYAML,
		map[string]string{"src/a.ts": "export function f(o: { a?: boolean }, b: boolean) { o.a &&= b; o.a ||= b; }\n"},
	)
	assert.Equal(t, 0, count(r.unit(t, "src/a.ts"), config.ItemLogicalOperator))
	entry, ok := r.uncovered(config.ConstructLogicalAssignment)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonNotCovered, entry.Reason)
	assert.Equal(t, 2, entry.Count)
	assert.Equal(t, "src/a.ts", entry.Example.Path)
	assert.Equal(t, 1, entry.Example.Line)
}
