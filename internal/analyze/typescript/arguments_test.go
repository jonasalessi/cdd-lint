package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestImportedProjectFunctionPassedByNameIsAFunctionArgument(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/lib.ts": "export function helper(x: number): number { return x; }\n",
		"src/a.ts":   "import { helper } from \"./lib\";\nexport const f = (xs: number[]) => xs.map(helper);\n",
	})
	u := r.unit(t, "src/a.ts")
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument))
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling), "helper is a function, not a type")
}

func TestFunctionLiteralsAndLocalFunctionsPassedAsArgumentsCount(t *testing.T) {
	u := measureFile(t, `export function f(xs: number[], p: Promise<number>) {
  const g = () => 1;
  function h(x: number) { return x; }
  p.then(function (v) { return v; });
  return xs.map(g).map(h).map((x) => x + g());
}
`)
	assert.Equal(t, 4, count(u, config.ItemFunctionArgument), "function expression, g, h and the arrow")
}

func TestStoredLambdaIsNotAFunctionArgument(t *testing.T) {
	assert.Equal(t, 0, count(measureFile(t, "export const f = () => 1;\n"), config.ItemFunctionArgument))
}

func TestJSXPropIsNotAFunctionArgument(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/b.tsx": "export const B = (p: { go: () => void }) => <button onClick={() => p.go()}>x</button>;\n",
	})
	assert.Equal(t, 0, count(r.unit(t, "src/b.tsx"), config.ItemFunctionArgument))
	_, listed := r.uncovered(config.ConstructFunctionProp)
	assert.False(t, listed, "function_argument covers JSX props")
}

func TestUnprovableNameArgumentIsADoubt(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/a.ts": "export function f(xs: number[], cb: (x: number) => void, n: number) { xs.forEach(cb); xs.push(n); }\n",
	})
	assert.Equal(t, 0, count(r.unit(t, "src/a.ts"), config.ItemFunctionArgument))
	doubt, ok := r.uncovered(config.ConstructFunctionArgument)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonDoubt, doubt.Reason)
	assert.Equal(t, 1, doubt.Count, "n is typed as a number, so it is provably not a function")
}

// argumentDoubts measures src as src/a.ts and returns how many
// function-argument doubts it raises.
func argumentDoubts(t *testing.T, src string) int {
	t.Helper()
	r := measure(t, config.UnitFile, map[string]string{"src/a.ts": src})
	assert.Equal(t, 0, count(r.unit(t, "src/a.ts"), config.ItemFunctionArgument))
	doubt, _ := r.uncovered(config.ConstructFunctionArgument)
	return doubt.Count
}

func TestPlainNameArgumentOutsideACallbackPositionIsNoDoubt(t *testing.T) {
	assert.Equal(
		t,
		0,
		argumentDoubts(t, "export function f(x, obj: { prop: number }) { console.log(x); g(obj.prop, x); }\n"+
			"function g(a: number, b: unknown) { return [a, b]; }\n"),
	)
}

func TestUnannotatedNameInACallbackPositionIsADoubt(t *testing.T) {
	assert.Equal(
		t,
		2,
		argumentDoubts(
			t,
			"export function f(xs: number[], handler, o: { run(): void }) { xs.forEach(handler); setTimeout(o.run); }\n",
		),
	)
}

func TestNameAnnotatedWithAFunctionAliasIsADoubt(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/types.ts": "export type Handler = (x: number) => void;\n",
		"src/a.ts": "import { Handler } from \"./types\";\ntype Local = () => void;\n" +
			"export function f(h: Handler, l: Local, n: number) { run(h); run(l); run(n); }\nfunction run(x: unknown) { return x; }\n",
	})
	doubt, ok := r.uncovered(config.ConstructFunctionArgument)
	require.True(t, ok)
	assert.Equal(t, 2, doubt.Count, "h and l carry a function type; n does not")
}
