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

func TestCommentInTypeAnnotationAndJSXPropDoesNotHideFunction(t *testing.T) {
	src := "export function run(cb: /* c */ () => void) { [1].map(cb); }\n"
	assert.Equal(t, 1, argumentDoubts(t, src), "comment before function type still raises doubt")

	res := resolveFile(t, "src/b.tsx", "export const B = () => <button onClick={/* c */ () => {}}>x</button>;\n")
	sighted := 0
	for _, s := range res.Sightings {
		if s.Construct == config.ConstructFunctionProp {
			sighted++
		}
	}
	assert.Equal(t, 1, sighted, "comment inside JSX expression still sights function_prop")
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

func TestNameAnnotatedWithFunctionIsADoubt(t *testing.T) {
	src := "export function f(cb: Function) { run(cb); }\nfunction run(x: unknown) { return x; }\n"
	assert.Equal(t, 1, argumentDoubts(t, src))
}

func TestLocalAnnotatedWithALocalTypeIsJudgedByThatType(t *testing.T) {
	src := "export function f(xs: number[], get: () => any) {\n" +
		"  type Handler = (x: number) => void;\n  interface Options { a?: number }\n" +
		"  const h: Handler = get();\n  const o: Options = get();\n  xs.forEach(h);\n  xs.forEach(o);\n}\n"
	assert.Equal(t, 1, argumentDoubts(t, src), "h, and not o")
}

func TestMemberOfThisInACallbackPositionIsADoubt(t *testing.T) {
	assert.Equal(t, 1, argumentDoubts(t, "export class A { run() {}\n go(xs: number[]) { xs.forEach(this.run); } }\n"))
}

func TestNewWithoutAnArgumentListPassesNoFunction(t *testing.T) {
	u := measureFile(t, "export const f = () => [new Map, new Promise((resolve) => resolve(1))];\n")
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument), "the executor of the Promise")
}

// argumentLib is a project module with a function, a constant of unknown
// content and an enum.
const argumentLib = "export function helper(x: number) { return x; }\nexport const registry = make();\n" +
	"export enum Plan { Gold }\nfunction make() { return { run: helper }; }\n"

// forEachOf is src/a.ts: declarations, then a statement that passes arg to
// forEach, then a function make that returns anything.
func forEachOf(declarations, arg string) string {
	return declarations + "\nexport const f = (xs: number[]) => xs.forEach(" + arg + ");\n" +
		"function make(): any { return null; }\n"
}

func TestModuleLevelNameInACallbackPositionIsJudgedByWhatItHolds(t *testing.T) {
	cases := []struct {
		name, declarations, arg string
		counted, doubted        int
	}{
		{"project function through a namespace", `import * as lib from "./lib";`, "lib.helper", 1, 0},
		{"enum member", `import { Plan } from "./lib";`, "Plan.Gold", 0, 0},
		{"member of an imported constant", `import { registry } from "./lib";`, "registry.run", 0, 1},
		{"imported constant of a call", `import { registry } from "./lib";`, "registry", 0, 1},
		{"namespace import", `import * as lib from "./lib";`, "lib", 0, 0},
		{"third-party import", `import { debounce } from "lodash";`, "debounce", 0, 1},
		{"global", "", "String", 0, 1},
		{"constant of a call", "const h = make();", "h", 0, 1},
		{"constant of a literal", "const n = 3;", "n", 0, 0},
		{"constant of a class expression", "const Model = class {};", "Model", 0, 0},
		{"class", "class Model {}", "Model", 0, 0},
		{"constant typed with a function alias", "type Handler = () => void;\nconst h: Handler = make();", "h", 0, 1},
		{"constant typed with a global type", "const el: HTMLElement = make();", "el", 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := measure(t, config.UnitFile, map[string]string{
				"src/lib.ts": argumentLib, "src/a.ts": forEachOf(c.declarations, c.arg),
			})
			doubt, _ := r.uncovered(config.ConstructFunctionArgument)
			assert.Equal(t, c.counted, count(r.unit(t, "src/a.ts"), config.ItemFunctionArgument))
			assert.Equal(t, c.doubted, doubt.Count)
		})
	}
}
