package java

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

// measureDeep measures src as the class Sample within deepBudget.
func measureDeep(t *testing.T, src string) (analyze.Unit, analyze.FileResult) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), deepBudget)
	defer cancel()
	a := newTestAnalyzer(t)
	facts, err := a.Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true})
	require.NoError(t, err)
	require.Empty(t, facts.Warnings)
	res, err := a.Resolve(ctx, facts, analyze.ResolveContext{Mode: config.UnitType})
	require.NoError(t, err)
	return unitNamed(t, res, "Sample"), res
}

// inMethod wraps body in the method f of the class Sample.
func inMethod(body string) string {
	return "class Sample { void f(int x) {\n" + body + "\n} }\n"
}

// nest writes opening deep times, then inner, then closing deep times.
func nest(opening, inner, closing string) string {
	return strings.Repeat(opening, deep) + inner + strings.Repeat(closing, deep)
}

// flatLoops is n loops side by side.
func flatLoops(n int) string {
	return strings.Repeat("while (x > 0) { x--; }\n", n)
}

func TestDeeplyNestedLoopsEachNestOnce(t *testing.T) {
	u, _ := measureDeep(t, inMethod(nest("while (x > 0) {\n", nest("{\n", flatLoops(100), "}\n"), "}\n")))
	assert.Equal(t, deep+100, count(u, config.ItemLoop))
	assert.Equal(t, deep-1+100, count(u, config.ItemNestedLoop))
}

func TestLoopsAndVariablesUnderDeeplyNestedBlocks(t *testing.T) {
	u, _ := measureDeep(t, inMethod(nest("{\n", flatLoops(100)+strings.Repeat("int v = 1;\n", 1000), "}\n")))
	assert.Equal(t, 100, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
	assert.Equal(t, 1000, count(u, config.ItemLocalVariable))
}

func TestLoopUnderDeeplyNestedLambdasIsOneDoubt(t *testing.T) {
	lambdas := nest("() -> { Runnable q = ", "null; while (x > 0) { }", " };")
	u, res := measureDeep(t, inMethod("while (x > 0) {\nRunnable r = "+lambdas+"\n}"))
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
	assert.Len(t, res.Doubts, 1)
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x == 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x == " + strings.Repeat("1", i%5+1) + ") { while (x > 0) { x--; } }\n")
	}
	b.WriteString("else { }")
	u, _ := measureDeep(t, inMethod(b.String()))
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, deep-1, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
}

// TestCollectStopsWhenTheRunEndsDuringTheWalk returns the run's error and
// no facts when the context ends after the parse.
func TestCollectStopsWhenTheRunEndsDuringTheWalk(t *testing.T) {
	src := inMethod(nest("{\n", flatLoops(1), "}\n"))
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
