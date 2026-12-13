package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
