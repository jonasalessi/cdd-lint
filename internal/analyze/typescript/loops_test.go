package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestEveryLoopFormIsOneLoop(t *testing.T) {
	u := measureFile(t, `export async function f(xs: number[], o: object, it: AsyncIterable<number>) {
  for (let i = 0; i < 1; i++) {}
  for (const x of xs) {}
  for (const k in o) {}
  for await (const v of it) {}
  while (false) {}
  do {} while (false);
  return xs.map((x) => x * 2);
}
`)
	assert.Equal(t, 6, count(u, config.ItemLoop), "map is not a loop")
}

func TestNestedLoopAddsOneButNotAcrossALambda(t *testing.T) {
	u := measureFile(t, `export function f(m: number[][]) {
  for (const r of m) { for (const x of r) { void x; } }
  for (const r of m) { r.forEach((x) => { for (let i = 0; i < x; i++) {} }); }
}
`)
	assert.Equal(t, 4, count(u, config.ItemLoop))
	assert.Equal(t, 1, count(u, config.ItemNestedLoop))
}

func TestIterationCallIsSighted(t *testing.T) {
	r := measure(
		t,
		config.UnitFile,
		map[string]string{"src/a.ts": "export const f = (xs: number[]) => xs.filter((x) => x > 1);\n"},
	)
	_, listed := r.uncovered(config.ConstructHigherOrderIteration)
	assert.False(t, listed, "loop and function_argument cover it")
}

func TestLoopInAFunctionThatALoopEnclosesIsANestedLoopDoubt(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{"src/a.ts": `export function f(m: number[][]) {
  for (const r of m) { r.forEach((x) => { for (let i = 0; i < x; i++) { for (;;) { break; } } }); }
  m.forEach(() => { while (false) {} });
}
`})
	assert.Equal(t, 1, count(r.unit(t, "src/a.ts"), config.ItemNestedLoop), "the for inside the for of the arrow")
	doubt, ok := r.uncovered(config.ConstructNestedLoop)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 1, doubt.Count, "a loop in a function that no loop encloses is no doubt")
	assert.Equal(t, 2, doubt.Example.Line)
	assert.Equal(t, loopAcrossFunction.text, doubt.Question)
}
