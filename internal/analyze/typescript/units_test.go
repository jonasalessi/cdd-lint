package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestModuleLevelLambdaTableIsMeasuredOutsideTypes(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/table.ts": "export const table: Record<string, (x?: string) => string> = {\n" +
			"  a: (x) => (x ? \"yes\" : \"no\"),\n" +
			"  b: (x) => x ?? (x === \"\" || x === \"z\" ? \"e\" : \"f\"),\n};\n" +
			"if (Math.random() > 2) { void 0; }\n",
	})
	u := r.unit(t, outsideTypes("src/table.ts"))
	assert.Equal(t, analyze.UnitKindOutsideTypes, u.Kind)
	assert.Equal(t, 1, u.Line)
	assert.Equal(t, 2, count(u, config.ItemConditionalExpression))
	assert.Equal(t, 1, count(u, config.ItemLogicalOperator))
	assert.Equal(t, 1, count(u, config.ItemOptionalChaining))
	assert.Equal(t, 1, count(u, config.ItemConditionalBranch))
}

func TestFreeFunctionsShareTheOutsideTypesUnit(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "export class A { f(a: boolean) { if (a) { return 1; } return 0; } }\n" +
			"export function g(b: boolean) { if (b) { return 2; } return 0; }\n" +
			"function h(c: boolean) { if (c) { return 3; } return 0; }\n",
	})
	class := r.unit(t, "A")
	assert.Equal(t, "class", class.Kind)
	assert.Equal(t, 1, count(class, config.ItemConditionalBranch))
	outside := r.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 2, count(outside, config.ItemConditionalBranch))
	assert.Equal(t, 2, outside.Line, "the first line of code outside types")
	assert.False(t, r.hasUnit("g"))
}

func TestEveryTopLevelTypeIsAUnit(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "export interface Shape { area(): number }\ntype Id = string;\nexport enum Plan { Gold }\n" +
			"export abstract class Base {}\n",
	})
	for name, kind := range map[string]string{"Shape": "interface", "Id": "type", "Plan": "enum", "Base": "class"} {
		assert.Equal(t, kind, r.unit(t, name).Kind, name)
	}
	assert.False(t, r.hasUnit(outsideTypes("src/a.ts")), "a file with only types has no outside unit")
}

func TestTypeInsideAFreeFunctionBillsToOutsideTypes(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "export function make() {\n" +
			"  class Local { run(a: boolean) { if (a) { return 1; } return 0; } }\n" +
			"  return new Local();\n}\n",
	})
	u := r.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling), "Local is part of the unit")
	assert.False(t, r.hasUnit("Local"))
}

func TestFileModeMakesOneUnitPerFile(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/a.ts": "export class A { f(a: boolean) { if (a) { return 1; } return 0; } }\n" +
			"export function g(b: boolean) { if (b) { return 2; } return 0; }\n",
	})
	u := r.unit(t, "src/a.ts")
	assert.Equal(t, analyze.UnitKindFile, u.Kind)
	assert.Equal(t, 1, u.Line)
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
	assert.False(t, r.hasUnit("A"))
}

func TestSyntaxErrorGivesAWarningAndNoUnits(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{"src/a.ts": "export function f( {\n"})
	require.Len(t, r.result.Files, 1)
	assert.Empty(t, r.result.Files[0].Units)
	assert.NotEmpty(t, r.result.Files[0].Warnings)
}

func TestTopLevelHTMLCommentMakesNoOutsideTypesUnit(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/a.ts": "<!-- html comment -->\nexport class A {}\n",
	})
	assert.True(t, r.hasUnit("A"))
	assert.False(t, r.hasUnit(outsideTypes("src/a.ts")))
}
