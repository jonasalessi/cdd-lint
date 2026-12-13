package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const javaDir = "src/main/java/com/acme/app/"
const kotlinDir = "src/main/kotlin/com/acme/app/"

// javaUnit measures one Java class named name with body inside its class.
func javaUnit(t *testing.T, name, body string) acceptanceUnit {
	t.Helper()
	src := "package com.acme.app;\n\npublic class " + name + " {\n" + body + "}\n"
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{javaDir + name + ".java": src})
	return run.unit(t, name)
}

// kotlinUnit measures one Kotlin file made of src and returns the unit name.
func kotlinUnit(t *testing.T, name, src string) acceptanceUnit {
	t.Helper()
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		kotlinDir + "Sample.kt": "package com.acme.app\n\n" + src,
	})
	return run.unit(t, name)
}

func TestAcceptanceJavaCaseKeywordsCountAsWritten(t *testing.T) { // US-17, US-18
	stacked := javaUnit(t, "Old", `  int f(int k) {
    switch (k) {
      case 1:
      case 2:
        return 1;
      default:
        return 0;
    }
  }
`)
	assert.Equal(t, 3, stacked.count("switch_case"))
	arrow := javaUnit(t, "Arrow", "  int f(int k) { return switch (k) { case 1, 2 -> 1; default -> 0; }; }\n")
	assert.Equal(t, 2, arrow.count("switch_case"))
}

func TestAcceptanceJavaNestedLoopAddsOne(t *testing.T) { // US-23
	unit := javaUnit(t, "Grid", `  void f(int[][] m) {
    for (int[] r : m) { for (int x : r) { System.out.println(x); } }
    while (false) { }
  }
`)
	assert.Equal(t, 3, unit.count("loop"))
	assert.Equal(t, 1, unit.count("nested_loop"))
}

func TestAcceptanceJavaMultiCatchAndResourcesCountAsBlocks(t *testing.T) { // US-30
	unit := javaUnit(t, "Io", `  void f() {
    try (java.io.StringReader r = new java.io.StringReader("x")) {
      r.read();
    } catch (java.io.IOException | RuntimeException e) {
      throw new IllegalStateException(e);
    } finally {
      System.out.println(1);
    }
  }
`)
	assert.Equal(t, 3, unit.count("exception_handling"))
}

func TestAcceptanceJavaFunctionArgumentsAndAnonymousClasses(t *testing.T) { // US-35, US-45
	unit := javaUnit(t, "Calls", `  Runnable keep() { return new Runnable() { public void run() { } }; }
  void f(java.util.List<String> xs, java.util.concurrent.Executor e) {
    xs.forEach(System.out::println);
    xs.removeIf(x -> x.isEmpty());
    e.execute(new Runnable() { public void run() { } });
  }
`)
	assert.Equal(t, 3, unit.count("function_argument"), "method reference, lambda, anonymous class argument")
	assert.Equal(t, 0, unit.count("inheritance"), "an anonymous class is never inheritance")
}

func TestAcceptanceJavaLogicalOperatorsCountPerOperator(t *testing.T) { // US-25, US-26
	unit := javaUnit(t, "Logic", "  boolean f(boolean a, boolean b, boolean c) { return a && b || !c & a; }\n")
	assert.Equal(t, 2, unit.count("logical_operator"))
}

func TestAcceptanceKotlinIfExpressionCountsAsBranches(t *testing.T) { // US-16
	unit := kotlinUnit(
		t,
		outsideTypes(kotlinDir+"Sample.kt"),
		"fun f(a: Boolean): Int {\n    val x = if (a) 1 else 2\n    return x\n}\n",
	)
	assert.Equal(t, 2, unit.count("conditional_branch"))
}

func TestAcceptanceKotlinEveryWhenArmCounts(t *testing.T) { // US-20
	unit := kotlinUnit(
		t,
		outsideTypes(kotlinDir+"Sample.kt"),
		"fun f(k: Int): Int {\n    return when (k) {\n        1, 2 -> 1\n        3 -> 2\n        else -> 0\n    }\n}\n",
	)
	assert.Equal(t, 3, unit.count("switch_case"))
}

func TestAcceptanceKotlinSafeCallAndElvisAreOptionalChaining(t *testing.T) { // US-29
	unit := kotlinUnit(
		t,
		outsideTypes(kotlinDir+"Sample.kt"),
		"fun f(s: String?): Int {\n    return s?.length ?: 0\n}\n",
	)
	assert.Equal(t, 2, unit.count("optional_chaining"))
	assert.Equal(t, 0, unit.count("logical_operator"))
}

func TestAcceptanceKotlinTrailingLambdaIsAFunctionArgument(t *testing.T) { // US-42
	unit := kotlinUnit(
		t,
		outsideTypes(kotlinDir+"Sample.kt"),
		"fun f(xs: List<Int>): List<Int> {\n    val g = { x: Int -> x }\n    return xs.map { it + 1 }.filter(::isOdd)\n}\n\nfun isOdd(x: Int) = x % 2 == 1\n",
	)
	assert.Equal(t, 2, unit.count("function_argument"), "trailing lambda and callable reference; not the stored g")
}

func TestAcceptanceKotlinInheritanceNeedsAProjectClass(t *testing.T) { // US-44, US-45
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin}, map[string]string{
		kotlinDir + "Base.kt":  "package com.acme.app\n\nopen class Base\n\ninterface Shape\n",
		kotlinDir + "Child.kt": "package com.acme.app\n\nclass Child : Base()\n\nclass Impl : Shape\n",
	})
	assert.Equal(t, 1, run.unit(t, "Child").count("inheritance"))
	assert.Equal(t, 1, run.unit(t, "Child").count("contextual_coupling"))
	assert.Equal(t, 0, run.unit(t, "Impl").count("inheritance"))
}
