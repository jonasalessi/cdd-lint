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

// deepBudget is how long reading one deeply nested file or long dotted name
// may take under race and cover. The rules read what encloses a node from the
// walk and a name is read in one pass, so the time grows with the number of
// nodes, while quadratic code takes several times the budget.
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

// flatLoops is n loops side by side.
func flatLoops(n int) string {
	return strings.Repeat("while (x > 0) { }\n", n)
}

func TestDeeplyNestedLoopsEachNestOnce(t *testing.T) {
	inner := nest("if (x > 0) {\n", flatLoops(100)+strings.Repeat("val v = 1\n", 1000), "}\n")
	u, _ := measureDeep(t, nest("while (x > 0) {\n", inner, "}\n"))
	assert.Equal(t, deep+100, count(u, config.ItemLoop))
	assert.Equal(t, deep-1+100, count(u, config.ItemNestedLoop))
	assert.Equal(t, 1000, count(u, config.ItemLocalVariable))
	assert.Equal(t, deep, count(u, config.ItemConditionalBranch))
}

func TestLoopsUnderDeeplyNestedWhenArmsAreNested(t *testing.T) {
	u, _ := measureDeep(t, "while (x > 0) {\n"+nest("when (x) { 1 -> {\n", flatLoops(100), "} else -> { } }\n")+"}")
	assert.Equal(t, 101, count(u, config.ItemLoop))
	assert.Equal(t, 100, count(u, config.ItemNestedLoop))
	assert.Equal(t, 2*deep, count(u, config.ItemSwitchCase))
}

func TestLoopsUnderDeeplyNestedLambdasAreDoubts(t *testing.T) {
	u, res := measureDeep(t, "while (x > 0) {\n"+nest("run {\n", flatLoops(100), "}\n")+"}")
	assert.Equal(t, 101, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
	assert.Len(t, res.Doubts, 100)
}

func TestDeeplyNestedTrailingLambdasEachCount(t *testing.T) {
	u, _ := measureDeep(t, nest("repeat(x) {\n", "x\n", "}\n"))
	assert.Equal(t, deep, count(u, config.ItemFunctionArgument))
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x == 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x == " + strings.Repeat("1", i%5+1) + ") { while (x > 0) { } }\n")
	}
	b.WriteString("else { }")
	u, _ := measureDeep(t, b.String())
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, deep-1, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
}

// TestCollectStopsWhenTheRunEndsDuringTheWalk returns the run's error and
// no facts when the context ends after the parse.
func TestCollectStopsWhenTheRunEndsDuringTheWalk(t *testing.T) {
	src := "fun f(x: Int) {\n" + nest("run {\n", flatLoops(1), "}\n") + "}\n"
	in := analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true}
	facts, err := newTestAnalyzer(t).Collect(&endsAfterParse{Context: t.Context()}, in)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, facts.Private)
}

// endsAfterParse is a run whose context ends once the parse has looked at
// it: Err is nil on the first call and context.Canceled from then on.
type endsAfterParse struct {
	context.Context
	looked bool
}

func (c *endsAfterParse) Err() error {
	if !c.looked {
		c.looked = true
		return nil
	}
	return context.Canceled
}
