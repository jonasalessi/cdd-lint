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

// deepBudget is how long measuring one deeply nested file may take. The
// rules read what encloses a node from the walk, so the time grows with the
// number of nodes, not with how deep they sit.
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

func TestDeeplyNestedLoopsEachNestOnce(t *testing.T) {
	u, _ := measureDeep(t, inMethod(strings.Repeat("while (x > 0) {\n", deep)+strings.Repeat("}\n", deep)))
	assert.Equal(t, deep, count(u, config.ItemLoop))
	assert.Equal(t, deep-1, count(u, config.ItemNestedLoop))
}

func TestLoopsUnderDeeplyNestedBlocksAreNotNested(t *testing.T) {
	loops := strings.Repeat("while (x > 0) { x--; }\n", 100)
	u, _ := measureDeep(t, inMethod(strings.Repeat("{\n", deep)+loops+strings.Repeat("}\n", deep)))
	assert.Equal(t, 100, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
}

func TestLoopUnderDeeplyNestedLambdasIsOneDoubt(t *testing.T) {
	var b strings.Builder
	b.WriteString("while (x > 0) {\nRunnable r = ")
	for range deep {
		b.WriteString("() -> { Runnable q = ")
	}
	b.WriteString("null; while (x > 0) { }")
	b.WriteString(strings.Repeat(" };", deep))
	b.WriteString("\n}")
	u, res := measureDeep(t, inMethod(b.String()))
	assert.Equal(t, 2, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
	assert.Len(t, res.Doubts, 1)
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x == 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x == " + strings.Repeat("1", i%5+1) + ") { }\n")
	}
	b.WriteString("else { }")
	u, _ := measureDeep(t, inMethod(b.String()))
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
}

func TestVariablesUnderDeeplyNestedIfsCount(t *testing.T) {
	vars := strings.Repeat("int v = 1;\n", 100)
	u, _ := measureDeep(t, inMethod(strings.Repeat("if (x > 0) {\n", deep)+vars+strings.Repeat("}\n", deep)))
	assert.Equal(t, 100, count(u, config.ItemLocalVariable))
	assert.Equal(t, deep, count(u, config.ItemConditionalBranch))
}
