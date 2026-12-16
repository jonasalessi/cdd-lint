package typescript

import (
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
// models, with a timeout of 5s. The rules read what encloses a node from
// the walk, so the time grows with the number of nodes, not with how deep
// they sit.
func measureDeep(t *testing.T, body string) run {
	t.Helper()
	yaml := strings.Replace(configYAML(config.UnitFile), "timeout: 30s", "timeout: 5s", 1)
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

func TestDeeplyNestedLoopsEachNestOnce(t *testing.T) {
	u := measureDeep(t, nest("while (x > 0) {\n", "", "}\n")).unit(t, "src/a.ts")
	assert.Equal(t, deep, count(u, config.ItemLoop))
	assert.Equal(t, deep-1, count(u, config.ItemNestedLoop))
}

func TestLoopUnderDeeplyNestedFunctionsIsOneDoubt(t *testing.T) {
	r := measureDeep(t, "while (x > 0) {\n"+nest("xs.forEach(() => {\n", "while (x > 0) { }\n", "});\n")+"}")
	assert.Equal(t, 2, count(r.unit(t, "src/a.ts"), config.ItemLoop))
	doubt, ok := r.uncovered(config.ConstructNestedLoop)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 1, doubt.Count)
}

func TestNamesUnderDeeplyNestedScopesResolve(t *testing.T) {
	level := "if (x > 0) {\nconst made = makeOrder(); const o: Order = made; xs.forEach(made as any);\n"
	u := measureDeep(t, nest(level, "", "}\n")).unit(t, "src/a.ts")
	assert.Equal(t, deep, count(u, config.ItemConditionalBranch))
	assert.Equal(t, 2*deep, count(u, config.ItemLocalVariable))
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
}

func TestLongElseIfChainCountsEachBranch(t *testing.T) {
	var b strings.Builder
	b.WriteString("if (x === 0) { }\n")
	for i := range deep - 1 {
		b.WriteString("else if (x === " + strings.Repeat("1", i%5+1) + ") { }\n")
	}
	b.WriteString("else { }")
	u := measureDeep(t, b.String()).unit(t, "src/a.ts")
	assert.Equal(t, deep+1, count(u, config.ItemConditionalBranch))
}
