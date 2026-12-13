package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptanceFreeFunctionsShareOneUnit(t *testing.T) { // US-1
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/a.ts": "export function f(a: boolean) { if (a) { return 1; } return 0; }\n" +
			"export function g(b: boolean) { if (b) { return 2; } return 0; }\n",
	})
	unit := run.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, "outside_types", unit.Kind)
	assert.Equal(t, 2, unit.count("conditional_branch"))
	assert.False(t, run.hasUnit("f"), "a free function is not a unit of its own")
}

func TestAcceptanceClassWithItsMethodsIsOneUnit(t *testing.T) { // US-2
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/app/Order.java": `package com.acme.app;
public class Order {
  int a(int x) { if (x > 0) { return 1; } return 0; }
  int b(int x) { if (x > 1) { return 2; } return 0; }
}
`,
	})
	assert.Equal(t, 2, run.unit(t, "Order").count("conditional_branch"))
}

func TestAcceptanceNestedAndAnonymousTypesBillToTheOuterType(t *testing.T) { // US-3
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/app/Outer.java": `package com.acme.app;
public class Outer {
  static class Inner { int f(int x) { if (x > 0) { return 1; } return 0; } }
  Runnable r() { return new Runnable() { public void run() { if (true) { } } }; }
}
`,
	})
	assert.Equal(t, 2, run.unit(t, "Outer").count("conditional_branch"))
	assert.False(t, run.hasUnit("Inner"))
}

func TestAcceptanceTypeInsideAFreeFunctionBillsToOutsideTypes(t *testing.T) { // US-4
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/a.ts": "export function make() {\n" +
			"  class Local { run(a: boolean) { if (a) { return 1; } return 0; } }\n" +
			"  return new Local();\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, outsideTypes("src/a.ts")).count("conditional_branch"))
	assert.False(t, run.hasUnit("Local"))
}

func TestAcceptanceGoMethodsInAnotherFileJoinTheirType(t *testing.T) { // US-5, US-13
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/a.go": "package pkg\n\ntype T struct{ n int }\n\nfunc (t T) A() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
		"pkg/b.go": "package pkg\n\nfunc (t T) B() int {\n\tfor i := 0; i < t.n; i++ {\n\t}\n\treturn 0\n}\n",
	})
	unit := run.unit(t, "T")
	assert.Equal(t, []string{"pkg/a.go", "pkg/b.go"}, unit.Files)
	assert.Equal(t, 1, unit.count("conditional_branch"))
	assert.Equal(t, 1, unit.count("loop"))
	loops := unit.occurrencesOf("loop")
	require.Len(t, loops, 1)
	assert.Equal(t, "pkg/b.go", loops[0].Path)
	assert.False(t, run.hasUnit(outsideTypes("pkg/b.go")), "b.go holds only methods of T")
}

func TestAcceptanceModuleLevelCodeIsMeasured(t *testing.T) { // US-6
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/table.ts": "export const table: Record<string, (x?: string) => string> = {\n" +
			"  a: (x) => (x ? \"yes\" : \"no\"),\n" +
			"  b: (x) => x ?? (x === \"\" || x === \"z\" ? \"e\" : \"f\"),\n};\n" +
			"if (Math.random() > 2) { console.log(\"top\"); }\n",
	})
	unit := run.unit(t, outsideTypes("src/table.ts"))
	assert.Equal(t, 2, unit.count("conditional_expression"))
	assert.Equal(t, 1, unit.count("logical_operator"))
	assert.Equal(t, 1, unit.count("optional_chaining"))
	assert.Equal(t, 1, unit.count("conditional_branch"))
}

func TestAcceptanceKotlinExtensionFunctionIsOutsideTypes(t *testing.T) { // US-7
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		"src/main/kotlin/com/acme/app/Order.kt": "package com.acme.app\n\nclass Order(val n: Int)\n",
		"src/main/kotlin/com/acme/app/OrderExt.kt": "package com.acme.app\n\n" +
			"fun Order.total(): Int {\n    if (n > 0) {\n        return n\n    }\n    return 0\n}\n\nval rate = 3\n",
	})
	unit := run.unit(t, outsideTypes("src/main/kotlin/com/acme/app/OrderExt.kt"))
	assert.Equal(t, 1, unit.count("conditional_branch"))
	assert.Equal(t, 1, unit.count("contextual_coupling"), "the receiver type Order")
	assert.Equal(t, 0, run.unit(t, "Order").count("conditional_branch"))
}

func TestAcceptanceFileWithOnlyTypesHasNoOutsideUnit(t *testing.T) { // US-8
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/a.ts": "export class A { f() { return 1; } }\n",
	})
	assert.True(t, run.hasUnit("A"))
	assert.False(t, run.hasUnit(outsideTypes("src/a.ts")))
}

func TestAcceptanceInterfacesAndAliasesAreUnits(t *testing.T) { // US-9
	run := measure(t, acceptanceConfig{lang: acceptanceTS}, map[string]string{
		"src/a.ts": "export interface Shape { area(): number }\nexport type Id = string;\nexport enum Plan { Gold, Silver }\n",
	})
	for _, name := range []string{"Shape", "Id", "Plan"} {
		assert.True(t, run.hasUnit(name), "%s is a top-level type", name)
	}
}

func TestAcceptanceFileModeMakesOneUnitPerFile(t *testing.T) { // US-10
	run := measure(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export class A { f(a: boolean) { if (a) { return 1; } return 0; } }\n" +
			"export function g(b: boolean) { if (b) { return 2; } return 0; }\n",
	})
	unit := run.unit(t, "src/a.ts")
	assert.Equal(t, "file", unit.Kind)
	assert.Equal(t, 2, unit.count("conditional_branch"))
	assert.False(t, run.hasUnit("A"))
}

func TestAcceptanceGoTestFileMethodStaysOnTheTestSide(t *testing.T) { // US-11
	run := measure(t, acceptanceConfig{lang: acceptanceGo, tests: []string{"**/*_test.go"}}, map[string]string{
		"pkg/a.go":      "package pkg\n\ntype T struct{ n int }\n",
		"pkg/a_test.go": "package pkg\n\nfunc (t T) helper() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	})
	assert.Equal(t, 0, run.unit(t, "T").count("conditional_branch"))
	testUnit := run.unit(t, outsideTypes("pkg/a_test.go"))
	assert.Equal(t, "test", testUnit.Side)
	assert.Equal(t, 1, testUnit.count("conditional_branch"))
	assert.Equal(t, 1, testUnit.count("contextual_coupling"), "T is referenced from the test side")
}

func TestAcceptanceMembersInAnExcludedFileStayOut(t *testing.T) { // US-12
	run := measure(t, acceptanceConfig{lang: acceptanceGo, exclude: []string{"pkg/gen.go"}}, map[string]string{
		"pkg/a.go":   "package pkg\n\ntype T struct{ n int }\n",
		"pkg/gen.go": "package pkg\n\nfunc (t T) G() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	})
	unit := run.unit(t, "T")
	assert.Equal(t, []string{"pkg/a.go"}, unit.Files)
	assert.Equal(t, 0, unit.count("conditional_branch"))
}

func TestAcceptanceHomonymUnitsAreQualified(t *testing.T) { // US-14
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/a/Item.java": "package com.acme.a;\npublic class Item {}\n",
		"src/main/java/com/acme/b/Item.java": "package com.acme.b;\npublic class Item {}\n",
	})
	units := run.report.units()
	require.Len(t, units, 2)
	assert.NotEqual(t, units[0].Name, units[1].Name)
	assert.Contains(t, units[0].Name+units[1].Name, "com.acme.a")
}
