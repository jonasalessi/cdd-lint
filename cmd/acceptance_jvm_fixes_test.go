package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Java and Kotlin rules that read nested types and type kinds from the
// project table, and the doubts and covers that decide what the uncovered
// list shows.

// itemsWithout returns every item of lang at 1 point except the ones named.
func itemsWithout(lang acceptanceLanguage, ids ...string) map[string]string {
	items := allItemsAt(lang, "1")
	for _, id := range ids {
		delete(items, id)
	}
	return items
}

// ratesKotlin declares a project object with a member function, an enum
// with its entries and a class with a nested class, in com.acme.rates.
var ratesKotlin = map[string]string{
	"src/main/kotlin/com/acme/rates/Rates.kt": "package com.acme.rates\n\nobject Rates {\n    fun rate() = 1\n}\n\n" +
		"enum class Plan {\n    GOLD, Gold\n}\n\nclass Outer {\n    class Inner\n}\n",
}

func TestAcceptanceKotlinMemberImportAddsNoCouplingToItsOwner(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, withFiles(ratesKotlin, map[string]string{
		kotlinDir + "Order.kt": "package com.acme.app\n\nimport com.acme.rates.Rates.rate\n" +
			"import com.acme.rates.Plan.GOLD\nimport com.acme.rates.Plan.Gold\n\n" +
			"class Order {\n    fun f() = rate() + GOLD.ordinal + Gold.ordinal\n}\n",
	}))
	assert.Equal(t, 0, run.unit(t, "Order").count("contextual_coupling"))
	_, doubted := run.report.uncovered("unresolved_import")
	assert.False(t, doubted, "a member import resolves through its type")
}

func TestAcceptanceKotlinImportOfANestedTypeCouplesToItsTopLevelType(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, withFiles(ratesKotlin, map[string]string{
		kotlinDir + "Order.kt": "package com.acme.app\n\nimport com.acme.rates.Outer.Inner\n\n" +
			"class Order(val a: Inner, val b: com.acme.rates.Outer)\n",
	}))
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestAcceptanceOnDemandImportOfNestedTypesResolvesThroughTheTable(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava, also: []acceptanceLanguage{acceptanceKotlin}},
		map[string]string{
			"src/main/java/com/acme/shared/Outer.java": "package com.acme.shared;\n\n" +
				"public class Outer {\n  public static class Inner {}\n  public interface Port {}\n}\n",
			javaDir + "Order.java": "package com.acme.app;\n\nimport com.acme.shared.Outer.*;\n\n" +
				"public class Order {\n  Inner a;\n  Port b;\n}\n",
			kotlinDir + "Bill.kt": "package com.acme.app\n\nimport com.acme.shared.Outer.*\n\nclass Bill(val a: Inner, val b: Port)\n",
		})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"), "both nested types couple to Outer")
	assert.Equal(t, 1, run.unit(t, "Bill").count("contextual_coupling"))
}

func TestAcceptanceJavaStaticImportOfANestedTypeNamesTheType(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/shared/Outer.java": "package com.acme.shared;\n\n" +
			"public class Outer {\n  public static class Inner {}\n  public static int rate() { return 1; }\n}\n",
		javaDir + "Order.java": "package com.acme.app;\n\nimport static com.acme.shared.Outer.Inner;\n" +
			"import static com.acme.shared.Outer.rate;\n\npublic class Order {\n  Inner a;\n  int r = rate();\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"), "Inner is a type, rate a member")
}

func TestAcceptanceKotlinBareSupertypeOfAProjectClassIsInheritance(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin, also: []acceptanceLanguage{acceptanceJava}},
		map[string]string{
			kotlinDir + "Base.kt":      "package com.acme.app\n\nopen class Base\n\ninterface Iface\n",
			javaDir + "JavaBase.java":  "package com.acme.app;\n\npublic class JavaBase {}\n",
			kotlinDir + "Child.kt":     "package com.acme.app\n\nclass Child : Base, Iface {\n    constructor() : super()\n}\n",
			kotlinDir + "FromJava.kt":  "package com.acme.app\n\nclass FromJava : JavaBase {\n    constructor() : super()\n}\n",
			kotlinDir + "OnlyIface.kt": "package com.acme.app\n\nclass OnlyIface : Iface\n",
		})
	assert.Equal(t, 1, run.unit(t, "Child").count("inheritance"), "Base, not Iface")
	assert.Equal(t, 1, run.unit(t, "FromJava").count("inheritance"), "a Java class is a project class too")
	assert.Equal(t, 0, run.unit(t, "OnlyIface").count("inheritance"))
}

func TestAcceptanceUnresolvedImportDoubtNeedsContextualCoupling(t *testing.T) {
	files := map[string]string{
		javaDir + "Order.java": "package com.acme.app;\n\nimport com.acme.app.dto.OrderDto;\n\n" +
			"public class Order {\n  OrderDto dto;\n}\n",
	}
	listed := measure(t, acceptanceConfig{lang: acceptanceJava}, files)
	_, ok := listed.report.uncovered("unresolved_import")
	assert.True(t, ok, "it would count as contextual coupling")

	dropped := measure(
		t,
		acceptanceConfig{lang: acceptanceJava, items: itemsWithout(acceptanceJava, "contextual_coupling")},
		files,
	)
	_, ok = dropped.report.uncovered("unresolved_import")
	assert.False(t, ok, "without contextual_coupling its answer changes nothing")
}

func TestAcceptanceLoopCoversNestedLoops(t *testing.T) {
	cases := map[string]acceptanceRun{
		"java": measure(t, acceptanceConfig{lang: acceptanceJava, items: itemsWithout(acceptanceJava, "nested_loop")},
			map[string]string{javaDir + "Grid.java": "package com.acme.app;\n\npublic class Grid {\n" +
				"  void f(int[][] m) { for (int[] r : m) { for (int x : r) { } } }\n}\n"}),
		"kotlin": measure(
			t,
			acceptanceConfig{lang: acceptanceKotlin, items: itemsWithout(acceptanceKotlin, "nested_loop")},
			map[string]string{kotlinDir + "Grid.kt": "package com.acme.app\n\n" +
				"fun f(m: List<List<Int>>) {\n    for (r in m) {\n        for (x in r) { }\n    }\n}\n"},
		),
	}
	for lang, run := range cases {
		_, ok := run.report.uncovered("nested_loop")
		assert.False(t, ok, "%s: loop counts the nested loop", lang)
	}
}

func TestAcceptanceKotlinTrailingLambdaAfterValueArgumentsIsCovered(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin, items: itemsWithout(acceptanceKotlin, "loop")},
		map[string]string{kotlinDir + "Sample.kt": "package com.acme.app\n\n" +
			"fun f(xs: List<Int>): Int {\n    repeat(3) { }\n    return xs.fold(0) { acc, x -> acc + x }\n}\n"})
	assert.Equal(t, 2, run.unit(t, outsideTypes(kotlinDir+"Sample.kt")).count("function_argument"))
	_, ok := run.report.uncovered("higher_order_iteration")
	assert.False(t, ok, "function_argument counted both calls")
}

func TestAcceptanceLoopAcrossALambdaIsANestedLoopDoubt(t *testing.T) {
	files := map[string]string{javaDir + "Grid.java": "package com.acme.app;\n\npublic class Grid {\n" +
		"  void f(java.util.List<Integer> xs) {\n    for (int x : xs) {\n" +
		"      xs.forEach(y -> { while (y > x) { } });\n    }\n  }\n}\n"}
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, files)
	assert.Equal(t, 0, run.unit(t, "Grid").count("nested_loop"))
	doubt, ok := run.report.uncovered("nested_loop")
	require.True(t, ok, "uncovered: %+v", run.report.Uncovered)
	assert.Equal(t, "doubt", doubt.Reason)
	assert.Equal(t, 6, doubt.Example.Line)
	assert.Contains(t, doubt.Question, "a loop encloses the lambda this loop runs in")

	moot := measure(
		t,
		acceptanceConfig{lang: acceptanceJava, items: itemsWithout(acceptanceJava, "nested_loop")},
		files,
	)
	_, ok = moot.report.uncovered("nested_loop")
	assert.False(t, ok, "without nested_loop its answer changes nothing")
}

func TestAcceptanceKotlinOneLineInterfaceFileIsMeasured(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		"src/main/kotlin/com/acme/billing/Invoice.kt": "package com.acme.billing\n\nclass Invoice\n",
		kotlinDir + "Repo.kt": "package com.acme.app\n\nimport com.acme.billing.Invoice\n\n" +
			"interface Repo { fun save(i: Invoice) }\n",
	})
	assert.NotContains(t, run.stdout, "syntax error")
	repo := run.unit(t, "Repo")
	assert.Equal(t, "interface", repo.Kind)
	assert.Equal(t, 5, repo.Line)
	assert.Equal(t, 1, repo.count("contextual_coupling"))
}

func TestAcceptanceKotlinInlineKDocBeforePropertiesIsMeasured(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		kotlinDir + "Sample.kt": "package com.acme.app\n\n" +
			"class Sample {\n" +
			"    /** First */ val a = 1\n" +
			"    /** Second */ val b = 2\n" +
			"    fun decide(x: Int): Int {\n" +
			"        if (x == 1) return a\n" +
			"        else if (x == 2) return b\n" +
			"        else if (x == 3) return a + b\n" +
			"        else if (x == 4) return a - b\n" +
			"        else if (x == 5) return a * b\n" +
			"        else if (x == 6) return a / b\n" +
			"        else if (x == 7) return a % b\n" +
			"        else return 0\n" +
			"    }\n" +
			"}\n",
	})
	assert.Empty(t, run.report.Warnings)
	assert.NotContains(t, run.stdout, "syntax error")
	assert.True(t, run.report.Blocked)
	sample := run.unit(t, "Sample")
	assert.Equal(t, "class", sample.Kind)
	assert.Equal(t, 3, sample.Line)
	assert.Equal(t, 8, sample.count("conditional_branch"))
	assert.Equal(t, "violation", sample.Status)
}

func TestAcceptanceKotlinSealedClassWithEightOneLineSubclassesFailsOverLimit(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin, limit: 7}, map[string]string{
		kotlinDir + "State.kt": "package com.acme.app\n\n" +
			"sealed class State {\n" +
			"    class S1 : State() { fun id() = 1 }\n" +
			"    class S2 : State() { fun id() = 2 }\n" +
			"    class S3 : State() { fun id() = 3 }\n" +
			"    class S4 : State() { fun id() = 4 }\n" +
			"    class S5 : State() { fun id() = 5 }\n" +
			"    class S6 : State() { fun id() = 6 }\n" +
			"    class S7 : State() { fun id() = 7 }\n" +
			"    class S8 : State() { fun id() = 8 }\n" +
			"}\n",
	})
	assert.Equal(t, 1, run.code)
	assert.Empty(t, run.report.Warnings)
	assert.NotContains(t, run.stdout, "syntax error")
	assert.True(t, run.report.Blocked)
	state := run.unit(t, "State")
	assert.Equal(t, "class", state.Kind)
	assert.Equal(t, 3, state.Line)
	assert.Equal(t, 8, state.count("inheritance"))
	assert.Equal(t, "violation", state.Status)
}
