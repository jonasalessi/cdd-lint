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

func TestLogicalAssignmentIsOnlyADoubt(t *testing.T) {
	r := measure(
		t,
		config.UnitFile,
		map[string]string{"src/a.ts": "export function f(o: { a?: boolean }, b: boolean) { o.a &&= b; o.a ||= b; }\n"},
	)
	assert.Equal(t, 0, count(r.unit(t, "src/a.ts"), config.ItemLogicalOperator))
	doubt, ok := r.uncovered(config.ConstructLogicalAssignment)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 2, doubt.Count)
}
