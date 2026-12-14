package jvm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// occurrencesOf returns every occurrence of item in the units of res.
func occurrencesOf(res analyze.FileResult, item config.ItemID) []analyze.Occurrence {
	var out []analyze.Occurrence
	for _, u := range res.Units {
		for _, o := range u.Occurrences {
			if o.Item == item {
				out = append(out, o)
			}
		}
	}
	return out
}

// sightingsOf returns the sightings of construct in res.
func sightingsOf(res analyze.FileResult, construct config.ConstructID) []analyze.Sighting {
	var out []analyze.Sighting
	for _, s := range res.Sightings {
		if s.Construct == construct {
			out = append(out, s)
		}
	}
	return out
}

func TestACountedConstructSpansItsNodeAndIsSightedWhereItStarts(t *testing.T) {
	cases := []struct {
		lang analyze.Language
		src  string
	}{
		{javaLanguage, "class A {\n    boolean f(boolean a, boolean b) {\n        return a && b;\n    }\n}\n"},
		{kotlinLanguage, "class A {\n    fun f(a: Boolean, b: Boolean): Boolean {\n        return a && b\n    }\n}\n"},
	}
	for _, tc := range cases {
		t.Run(string(tc.lang.Spec.ID), func(t *testing.T) {
			res := resolveSource(t, tc.lang, tc.src)
			path := inlinePath(tc.lang)
			want := analyze.Occurrence{
				Item: config.ItemLogicalOperator, Path: path, Count: 1, Line: 3, Col: 18, EndLine: 3, EndCol: 20,
			}
			assert.Equal(t, []analyze.Occurrence{want}, occurrencesOf(res, config.ItemLogicalOperator))
			sighting := analyze.Sighting{Construct: config.ConstructLogicalOperator, Path: path, Line: 3, Col: 18}
			assert.Equal(t, []analyze.Sighting{sighting}, sightingsOf(res, config.ConstructLogicalOperator))
		})
	}
}

func TestALoopInsideAnotherLoopOfItsFunctionIsANestedLoop(t *testing.T) {
	cases := []struct {
		lang analyze.Language
		src  string
	}{
		{javaLanguage, "class A {\n    void f(int[] xs) {\n        for (int x : xs) {\n" +
			"            for (int y : xs) {}\n        }\n    }\n}\n"},
		{kotlinLanguage, "class A {\n    fun f(xs: List<Int>) {\n        for (x in xs) {\n" +
			"            for (y in xs) {}\n        }\n    }\n}\n"},
	}
	for _, tc := range cases {
		t.Run(string(tc.lang.Spec.ID), func(t *testing.T) {
			res := resolveSource(t, tc.lang, tc.src)
			nested := occurrencesOf(res, config.ItemNestedLoop)
			require.Len(t, nested, 1)
			assert.Equal(t, []int{4, 13}, []int{nested[0].Line, nested[0].Col}, "counted at the inner keyword")
			assert.Empty(t, res.Doubts)
		})
	}
}

func TestALoopAcrossALambdaIsADoubtNotANestedLoop(t *testing.T) {
	cases := []struct {
		lang analyze.Language
		src  string
		col  int
	}{
		{javaLanguage, "class A {\n    void f(java.util.List<Integer> xs) {\n        for (int x : xs) {\n" +
			"            xs.forEach(y -> { for (int z : xs) {} });\n        }\n    }\n}\n", 31},
		{kotlinLanguage, "class A {\n    fun f(xs: List<Int>) {\n        for (x in xs) {\n" +
			"            xs.forEach { for (z in xs) {} }\n        }\n    }\n}\n", 26},
	}
	for _, tc := range cases {
		t.Run(string(tc.lang.Spec.ID), func(t *testing.T) {
			res := resolveSource(t, tc.lang, tc.src)
			assert.Empty(t, occurrencesOf(res, config.ItemNestedLoop))
			require.Len(t, res.Doubts, 1)
			doubt := res.Doubts[0]
			assert.Equal(t, config.ConstructNestedLoop, doubt.Construct)
			assert.Equal(t, config.ItemNestedLoop, doubt.Instead, "it would count as a nested loop")
			assert.Equal(t, inlinePath(tc.lang), doubt.Path)
			assert.Equal(t, []int{4, tc.col}, []int{doubt.Line, doubt.Col}, "raised at the inner keyword")
			assert.NotEmpty(t, doubt.Question)
		})
	}
}
