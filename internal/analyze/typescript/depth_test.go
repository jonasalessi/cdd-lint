package typescript

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// deep is how many levels the depth tests nest a construct.
const deep = 4000

// measureDeep measures the function f whose body is body, beside the
// models, with a timeout of 10s, which a race-detecting build on a
// shared runner needs for the whole pipeline. The rules read what encloses a node from
// the walk, so the time grows with the number of nodes, not with how deep
// they sit.
func measureDeep(t *testing.T, body string) run {
	t.Helper()
	yaml := strings.Replace(configYAML(config.UnitFile), "timeout: 30s", "timeout: 10s", 1)
	src := "import { Order, makeOrder } from \"./models/order\";\n" +
		"export function f(x: number, xs: number[]) {\n" + body + "\n}\n"
	r := measureWith(t, yaml, withModels(map[string]string{"src/a.ts": src}))
	require.False(t, r.result.Partial, "measured within the timeout")
	return r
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
	body := nest("while (x > 0) {\n", nest("{\n", flatLoops(100), "}\n"), "}\n")
	u := measureDeep(t, body).unit(t, "src/a.ts")
	assert.Equal(t, deep+100, count(u, config.ItemLoop))
	assert.Equal(t, deep-1+100, count(u, config.ItemNestedLoop))
}

func TestLoopsUnderDeeplyNestedFunctionsAreDoubts(t *testing.T) {
	r := measureDeep(t, "while (x > 0) {\n"+nest("xs.forEach(() => {\n", flatLoops(100), "});\n")+"}")
	assert.Equal(t, 101, count(r.unit(t, "src/a.ts"), config.ItemLoop))
	doubt, ok := r.uncovered(config.ConstructNestedLoop)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 100, doubt.Count)
}

func TestNamesUnderDeeplyNestedScopesResolve(t *testing.T) {
	level := "if (x) {\nconst o: Order = makeOrder(); xs.map(o);\n"
	r := measureDeep(t, nest(level, "", "}\n"))
	u := r.unit(t, "src/a.ts")
	assert.Equal(t, deep, count(u, config.ItemLocalVariable))
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
	assert.Zero(t, count(u, config.ItemFunctionArgument), "o is an Order")
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x === 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x === " + strings.Repeat("1", i%5+1) + ") { while (x > 0) { } }\n")
	}
	b.WriteString("else { }")
	u := measureDeep(t, b.String()).unit(t, "src/a.ts")
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, deep-1, count(u, config.ItemLoop))
	assert.Zero(t, count(u, config.ItemNestedLoop))
}

// TestCollectStopsWhenTheRunEndsDuringTheWalk returns the run's error and
// no facts when the context ends after the parse.
func TestCollectStopsWhenTheRunEndsDuringTheWalk(t *testing.T) {
	a := NewAnalyzer(analyze.Options{})
	closer, ok := a.(io.Closer)
	require.True(t, ok)
	defer func() { require.NoError(t, closer.Close()) }()
	src := "export function f(x: number) {\n" + nest("{\n", flatLoops(1), "}\n") + "}\n"
	in := analyze.CollectInput{Path: "src/a.ts", Src: []byte(src), Full: true}
	facts, err := a.Collect(&endsAfterParse{Context: t.Context()}, in)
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
