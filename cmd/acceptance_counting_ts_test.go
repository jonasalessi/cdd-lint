package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tsUnit measures src as src/a.ts in file mode and returns its one unit.
func tsUnit(t *testing.T, src string) acceptanceUnit {
	t.Helper()
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{"src/a.ts": src})
	return run.unit(t, "src/a.ts")
}

// tsRun is tsUnit when the test also needs the uncovered list.
func tsRun(t *testing.T, files map[string]string) acceptanceRun {
	t.Helper()
	return measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, files)
}

func TestAcceptanceIfElseCountsEachBranch(t *testing.T) { // US-15
	assert.Equal(t, 2, tsUnit(t, "export function f(a: boolean) { if (a) { return 1; } else { return 2; } }\n").
		count("conditional_branch"))
	assert.Equal(
		t,
		3,
		tsUnit(
			t,
			"export function f(a: number) { if (a > 1) { return 1; } else if (a > 0) { return 2; } else { return 3; } }\n",
		).
			count("conditional_branch"),
	)
}

func TestAcceptanceTypeScriptStackedCasesAndDefaultCount(t *testing.T) { // US-17
	unit := tsUnit(t, `export function f(k: string) {
  switch (k) { case "a": case "b": return 1; case "c": return 2; default: return 3; }
}
`)
	assert.Equal(t, 4, unit.count("switch_case"))
	assert.Equal(t, 0, unit.count("conditional_branch"))
}

func TestAcceptanceTernaryIsItsOwnItemInsideJSX(t *testing.T) { // US-21
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/c.tsx": "export const C = (p: { a: boolean }) => <div>{p.a ? <b /> : <i />}</div>;\n" +
			"export const n = (a: boolean) => (a ? 1 : 2);\n",
	})
	unit := run.unit(t, "src/c.tsx")
	assert.Equal(t, 2, unit.count("conditional_expression"))
	assert.Equal(t, 0, unit.count("conditional_branch"))
}

func TestAcceptanceEveryLoopFormCountsAndIterationCallsDoNot(t *testing.T) { // US-22
	unit := tsUnit(t, `export async function f(xs: number[], o: object, it: AsyncIterable<number>) {
  for (let i = 0; i < 1; i++) {}
  for (const x of xs) {}
  for (const k in o) {}
  for await (const v of it) {}
  while (false) {}
  do {} while (false);
  return xs.map((x) => x * 2).filter((x) => x > 1);
}
`)
	assert.Equal(t, 6, unit.count("loop"))
	assert.Equal(t, 2, unit.count("function_argument"))
}

func TestAcceptanceNestedLoopAddsOneAndALambdaBreaksTheNesting(t *testing.T) { // US-23, US-24
	unit := tsUnit(t, `export function f(m: number[][]) {
  for (const r of m) { for (const x of r) { console.log(x); } }
  for (const r of m) { r.forEach((x) => { for (let i = 0; i < x; i++) {} }); }
}
`)
	assert.Equal(t, 4, unit.count("loop"))
	assert.Equal(t, 1, unit.count("nested_loop"))
}

func TestAcceptanceLogicalOperatorsCountPerOperator(t *testing.T) { // US-25, US-26
	assert.Equal(t, 1, tsUnit(t, "export const f = (a: boolean, b: boolean) => a && b;\n").count("logical_operator"))
	assert.Equal(
		t,
		2,
		tsUnit(t, "export const f = (a: boolean, b: boolean, c: boolean) => a && b || c;\n").count("logical_operator"),
	)
	assert.Equal(
		t,
		0,
		tsUnit(t, "export const f = (a: number, b: number) => !(a & b) || 0;\n").count("conditional_branch"),
	)
	assert.Equal(
		t,
		1,
		tsUnit(t, "export const f = (a: number, b: number) => !(a & b) || 0;\n").count("logical_operator"),
	)
}

func TestAcceptanceLogicalAssignmentCountsAsLogicalOperator(t *testing.T) { // TC-L3
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export function f(o: { a?: boolean }, b: boolean) { o.a &&= b; o.a ||= b; return o; }\n",
	})
	run := checkJSON(t, dir)
	assert.Equal(t, 0, run.code)
	u := run.unit(t, "src/a.ts")
	assert.Equal(t, 2, u.count("logical_operator"))
	assert.Len(t, u.occurrencesOf("logical_operator"), 2)
	_, listed := run.report.uncovered("logical_assignment")
	assert.False(t, listed, "&&= and ||= are covered by logical_operator, not doubts")

	stdout, stderr, code := runCdd(t, dir, "check", "--all", "--explain")
	assert.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stdout, "src/a.ts:1:57-1:60 logical_operator +1")
	assert.Contains(t, stdout, "src/a.ts:1:68-1:71 logical_operator +1")
	assert.NotContains(t, stdout, "logical_assignment")
}

func TestAcceptanceOptionalChainingIsItsOwnItem(t *testing.T) { // US-28
	unit := tsUnit(
		t,
		"export function f(o?: { a?: { b: number } }, d?: number) { let x = o?.a?.b ?? 0; d ??= 1; return x + d; }\n",
	)
	assert.Equal(t, 4, unit.count("optional_chaining"))
	assert.Equal(t, 0, unit.count("logical_operator"))
	assert.Equal(t, 0, unit.count("conditional_branch"))
}

func TestAcceptanceTryCatchFinallyCountsEachBlock(t *testing.T) { // US-30, US-31
	unit := tsUnit(t, `export function f() {
  try { return 1; } catch { throw new Error("x"); } finally { console.log(1); }
}
export function p() { return Promise.resolve(1).catch(() => 0); }
`)
	assert.Equal(t, 3, unit.count("exception_handling"))
	assert.Equal(t, 1, unit.count("function_argument"), "the .catch callback is a function argument")
}

func TestAcceptanceFunctionArgumentsAtTheCallSite(t *testing.T) { // US-35, US-36, US-38, US-41
	run := tsRun(t, map[string]string{
		"src/lib.ts": "export function helper(x: number): number { return x; }\n",
		"src/a.ts": `import { helper } from "./lib";
export function f(xs: number[], p: Promise<number>) {
  const g = () => 1;
  p.then(function (v) { return v; });
  return xs.map(helper).map((x) => x + g());
}
`,
	})
	unit := run.unit(t, "src/a.ts")
	assert.Equal(t, 3, unit.count("function_argument"), "function expression, helper, arrow; not the stored g")
	assert.Equal(t, 0, unit.count("contextual_coupling"), "helper is a function, not a type")
}

func TestAcceptanceUnprovableFunctionNameIsADoubt(t *testing.T) { // US-37
	run := tsRun(
		t,
		map[string]string{"src/a.ts": "export function f(xs: number[], cb: (x: number) => void) { xs.forEach(cb); }\n"},
	)
	assert.Equal(t, 0, run.unit(t, "src/a.ts").count("function_argument"))
	doubt, ok := run.report.uncovered("function_argument")
	require.True(t, ok)
	assert.Equal(t, "doubt", doubt.Reason)
}

func TestAcceptanceJSXFunctionPropsDoNotCount(t *testing.T) { // US-40
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/b.tsx": "export const B = (p: { go: () => void }) => <button onClick={() => p.go()}>x</button>;\n",
	})
	assert.Equal(t, 0, run.unit(t, "src/b.tsx").count("function_argument"))
	_, listed := run.report.uncovered("function_prop")
	assert.False(t, listed, "function_argument mentions JSX props, so they are covered")
}

func TestAcceptanceFunctionArgumentsOnlyInProductionWhenScoped(t *testing.T) { // US-43, US-63
	items := allItemsAt(acceptanceTS, "1")
	items["function_argument"] = "{points: 1, applies_to: production}"
	run := measure(
		t,
		acceptanceConfig{lang: acceptanceTS, unit: "file", items: items, tests: []string{"**/*.test.ts"}},
		map[string]string{
			"src/a.ts":      "export const f = (xs: number[]) => xs.map((x) => x);\n",
			"src/a.test.ts": "export const g = (xs: number[]) => xs.map((x) => x);\n",
		},
	)
	assert.Equal(t, 1, run.unit(t, "src/a.ts").count("function_argument"))
	testUnit := run.unit(t, "src/a.test.ts")
	assert.Equal(t, "test", testUnit.Side)
	assert.Equal(t, 0, testUnit.count("function_argument"))
}

func TestAcceptanceExtendsOfAProjectClassIsInheritanceAndCoupling(t *testing.T) { // US-44, US-47
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/base.ts": "export class Base {}\nexport interface Shape {}\n",
		"src/a.ts": `import { Base, Shape } from "./base";
import { EventEmitter } from "events";
export class Child extends Base {}
export class Impl implements Shape {}
export interface Wide extends Shape {}
export class Emitter extends EventEmitter {}
`,
	})
	child := run.unit(t, "Child")
	assert.Equal(t, 1, child.count("inheritance"))
	assert.Equal(t, 1, child.count("contextual_coupling"))
	for _, name := range []string{"Impl", "Wide", "Emitter"} { // US-45
		assert.Equal(t, 0, run.unit(t, name).count("inheritance"), name)
	}
	assert.Equal(t, 1, run.unit(t, "Impl").count("contextual_coupling"), "implements still names the type")
}

func TestAcceptanceCommentsAndStringsDoNotCountButSubstitutionsDo(t *testing.T) { // US-46
	unit := tsUnit(t, "// if (a) { } else { }\nexport const s = \"if (a && b) { }\";\n"+
		"export const t = (a: boolean) => `x ${a ? 1 : 2}`;\n")
	assert.Equal(t, 0, unit.count("conditional_branch"))
	assert.Equal(t, 0, unit.count("logical_operator"))
	assert.Equal(t, 1, unit.count("conditional_expression"))
}

func TestAcceptanceDecoratorsAreListedAsUncovered(t *testing.T) { // US-78
	run := tsRun(t, map[string]string{"src/a.ts": "function log(_: unknown) {}\n@log\nexport class A {}\n"})
	entry, ok := run.report.uncovered("decorator")
	require.True(t, ok)
	assert.Equal(t, "not_covered", entry.Reason)
	assert.Equal(t, 1, entry.Count)
	assert.Equal(t, "src/a.ts", entry.Example.Path)
}
