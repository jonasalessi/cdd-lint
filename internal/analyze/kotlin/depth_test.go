package kotlin

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// deep is how many levels the depth tests nest a construct.
const deep = 4000

// deepBudget is how long measuring one deeply nested file may take. The
// rules read what encloses a node from the walk, so the time grows with the
// number of nodes, not with how deep they sit.
const deepBudget = 5 * time.Second

// measureDeep measures the function f whose body is body within
// deepBudget, and returns the outside-types unit and the whole result.
func measureDeep(t *testing.T, body string) (analyze.Unit, analyze.FileResult) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), deepBudget)
	defer cancel()
	a := newTestAnalyzer(t)
	src := "fun f(x: Int) {\n" + body + "\n}\n"
	facts, err := a.Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true})
	require.NoError(t, err)
	require.Empty(t, facts.Warnings)
	res, err := a.Resolve(ctx, facts, analyze.ResolveContext{Mode: config.UnitType})
	require.NoError(t, err)
	return unitNamed(t, res, inlinePath+" (outside types)"), res
}

// nest writes opening deep times, then inner, then closing deep times.
func nest(opening, inner, closing string) string {
	return strings.Repeat(opening, deep) + inner + strings.Repeat(closing, deep)
}

func TestDeeplyNestedLoopsEachNestOnce(t *testing.T) {
	u, _ := measureDeep(t, nest("while (x > 0) {\n", "", "}\n"))
	assert.Equal(t, deep, count(u, config.ItemLoop))
	assert.Equal(t, deep-1, count(u, config.ItemNestedLoop))
}

func TestLoopUnderDeeplyNestedWhenArmsIsNested(t *testing.T) {
	u, _ := measureDeep(
		t,
		"while (x > 0) {\n"+nest("when (x) { 1 -> {\n", "while (x > 0) { }\n", "} else -> { } }\n")+"}",
	)
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Equal(t, 1, count(u, config.ItemNestedLoop))
	assert.Equal(t, 2*deep, count(u, config.ItemSwitchCase))
}

func TestLoopUnderDeeplyNestedLambdasIsOneDoubt(t *testing.T) {
	u, res := measureDeep(t, "while (x > 0) {\n"+nest("run {\n", "while (x > 0) { }\n", "}\n")+"}")
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
	assert.Len(t, res.Doubts, 1)
}

func TestDeeplyNestedTrailingLambdasEachCount(t *testing.T) {
	u, _ := measureDeep(t, nest("g(x) {\n", "x\n", "}\n"))
	assert.Equal(t, deep, count(u, config.ItemFunctionArgument))
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x == 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x == " + strings.Repeat("1", i%5+1) + ") { }\n")
	}
	b.WriteString("else { }")
	u, _ := measureDeep(t, b.String())
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
}

func TestPropertiesUnderDeeplyNestedIfsCount(t *testing.T) {
	u, _ := measureDeep(t, nest("if (x > 0) {\n", strings.Repeat("val v = 1\n", 100), "}\n"))
	assert.Equal(t, 100, count(u, config.ItemLocalVariable))
	assert.Equal(t, deep, count(u, config.ItemConditionalBranch))
}
