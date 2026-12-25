package kotlin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The pinned grammar rejects these one-line class bodies; the analyzer
// reads them through a patched parse.

func TestOneLineClassBodyIsMeasured(t *testing.T) {
	res := measure(t, "package a\n\nclass R { val x = 1 }\nclass Q { val y = 2 }\n")
	require.Len(t, res.Units, 2)
	r := unitNamed(t, res, "R")
	assert.Equal(t, []int{3, 1}, []int{r.Line, r.Col}, "a patched parse keeps every position")
	assert.Equal(t, 1, count(r, config.ItemLocalVariable))
	assert.Equal(t, []int{4, 1}, []int{unitNamed(t, res, "Q").Line, unitNamed(t, res, "Q").Col})
}

func TestOneLineInterfaceBeforeAnEnumIsMeasured(t *testing.T) {
	res := measure(t, "interface S { fun save(i: Int) }\nenum class E { A, B; fun f() = 1 }\n")
	assert.Len(t, res.Units, 2)
}

func TestOneLineBodiesNestedInOneLineBodiesAreMeasured(t *testing.T) {
	res := measure(t, "class C { companion object { val x = 1 } }\n")
	assert.Equal(t, 1, count(unitNamed(t, res, "C"), config.ItemLocalVariable))
}

func TestStringTemplateBraceIsNeverPatched(t *testing.T) {
	a := newTestAnalyzer(t)
	src := "class T { val s = \"${ x }\"; val y = 1 }\n"
	facts := collect(t, a, src)
	require.Empty(t, facts.Warnings)
	assert.Len(t, resolve(t, a, facts, config.UnitType).Units, 1)
}

func TestReparseStoppedByTheRunPropagatesErrorAndKeepsTheFirst(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))
	src := []byte("class R { val x = 1 }\n")
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)
	require.True(t, first.RootNode().HasError(), "the pinned grammar rejects the one-line body")
	stopped := func([]byte, *ts.Tree) (*ts.Tree, error) { return nil, context.DeadlineExceeded }
	tree, patched, err := reparsePatched(g, first, src, stopped)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, tree)
	assert.Nil(t, patched)
	assert.True(t, first.RootNode().HasError(), "the first tree is the caller's and stays open")
}

func TestFileThePatchCannotFixKeepsItsWarning(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "class V { fun f( }\nclass W { val x = 1 }\n")
	require.Len(t, facts.Warnings, 1)
	assert.Equal(t, "syntax error at 1:1", facts.Warnings[0])
	assert.Empty(t, facts.Declarations)
}

func TestInlineKDocBeforePropertiesIsMeasured(t *testing.T) {
	src := "class Sample {\n" +
		"    /** First property */ val a = 1\n" +
		"    /** Second property */ val b = 2\n" +
		"    fun check(x: Boolean) = if (x) a else b\n" +
		"}\n"
	res := measure(t, src)
	require.Len(t, res.Units, 1)
	u := unitNamed(t, res, "Sample")
	assert.Equal(t, []int{1, 1}, []int{u.Line, u.Col})
	assert.Equal(t, 2, count(u, config.ItemLocalVariable))
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
	var branchSpans [][4]int
	for _, o := range u.Occurrences {
		if o.Item == config.ItemConditionalBranch {
			branchSpans = append(branchSpans, [4]int{o.Line, o.Col, o.EndLine, o.EndCol})
		}
	}
	assert.Equal(t, [][4]int{{4, 29, 4, 31}, {4, 38, 4, 42}}, branchSpans)
}

func TestInlineBlockCommentsBeforeDeclarationsAreMeasured(t *testing.T) {
	utf8Prefix := "/** café 日本語 */ "
	cases := []struct {
		name     string
		src      string
		unit     string
		line     int
		col      int
		branches int
		vars     int
	}{
		{
			name: "before second class method",
			src: "class A {\n" +
				"    fun first() = 1\n" +
				"    /* second */ fun second(x: Boolean) = if (x) 1 else 2\n" +
				"}\n",
			unit: "A", line: 1, col: 1, branches: 2,
		},
		{
			name: "before second top-level function at column 1 with space",
			src: "fun first() = 1\n" +
				"/* second */ fun second(x: Boolean) = if (x) 1 else 2\n",
			unit: inlinePath + " (outside types)", line: 1, col: 1, branches: 2,
		},
		{
			name: "before second top-level function at column 1 without space",
			src: "fun first() = 1\n" +
				"/* second */fun second(x: Boolean) = if (x) 1 else 2\n",
			unit: inlinePath + " (outside types)", line: 1, col: 1, branches: 2,
		},
		{
			name: "before second statement in function",
			src: "fun f(x: Boolean): Int {\n" +
				"    val a = 1\n" +
				"    /* second */ val b = 2\n" +
				"    if (x) return a + b\n" +
				"    return 0\n" +
				"}\n",
			unit: inlinePath + " (outside types)", line: 1, col: 1, branches: 1, vars: 2,
		},
		{
			name: "multiline block comment ending on declaration line",
			src: "class A {\n" +
				"    val a = 1\n" +
				"    /* line 1\n" +
				"       line 2 */ fun f(x: Boolean) = if (x) a else 0\n" +
				"}\n",
			unit: "A", line: 1, col: 1, branches: 2, vars: 1,
		},
		{
			name: "nested block comments",
			src: "class A {\n" +
				"    val a = 1\n" +
				"    /* outer /* inner */ still outer */ fun f(x: Boolean) = if (x) a else 0\n" +
				"}\n",
			unit: "A", line: 1, col: 1, branches: 2, vars: 1,
		},
		{
			name: "block comment before closing brace",
			src: "class A {\n" +
				"    val a = 1\n" +
				"    fun f(x: Boolean) = if (x) a else 0\n" +
				"/* end */}\n",
			unit: "A", line: 1, col: 1, branches: 2, vars: 1,
		},
		{
			name: "CRLF line endings",
			src: "class A {\r\n" +
				"    /** first */ val a = 1\r\n" +
				"    /** second */ val b = 2\r\n" +
				"    fun f(x: Boolean) = if (x) a else b\r\n" +
				"}\r\n",
			unit: "A", line: 1, col: 1, branches: 2, vars: 2,
		},
		{
			name: "multi-byte UTF-8 in inline KDoc preserves byte column",
			src: "class First\n" +
				utf8Prefix + "class Target {\n" +
				"    fun f(x: Boolean) = if (x) 1 else 0\n" +
				"}\n",
			unit: "Target", line: 2, col: len(utf8Prefix) + 1, branches: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := measure(t, tc.src)
			u := unitNamed(t, res, tc.unit)
			assert.Equal(t, []int{tc.line, tc.col}, []int{u.Line, u.Col})
			assert.Equal(t, tc.branches, count(u, config.ItemConditionalBranch))
			assert.Equal(t, tc.vars, count(u, config.ItemLocalVariable))
		})
	}
}

func TestManyConsecutiveInlineCommentedDeclarationsAreMeasured(t *testing.T) {
	var b strings.Builder
	b.WriteString("class Many {\n")
	for i := range 20 {
		fmt.Fprintf(&b, "    /** prop %d */ val p%d = %d\n", i, i, i)
	}
	b.WriteString("}\n")
	res := measure(t, b.String())
	require.Len(t, res.Units, 1)
	assert.Equal(t, 20, count(unitNamed(t, res, "Many"), config.ItemLocalVariable))
}

func TestInlineBlockCommentCombinedWithOneLineClassBodyIsMeasured(t *testing.T) {
	cases := []struct {
		name string
		src  string
		vars int
	}{
		{name: "comment before member", src: "class User { /* c */ val x = 1 }\n", vars: 1},
		{name: "comment before brace", src: "class User { val x = 1/* c */}\n", vars: 1},
		{
			name: "inline KDoc properties with nested one-line class body",
			src: "class User {\n" +
				"    /** a */ val a = 1\n" +
				"    /** b */ val b = 2\n" +
				"    class Inner { val c = 3 }\n" +
				"}\n",
			vars: 3,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := measure(t, tc.src)
			require.Len(t, res.Units, 1)
			u := unitNamed(t, res, "User")
			assert.Equal(t, []int{1, 1}, []int{u.Line, u.Col})
			assert.Equal(t, tc.vars, count(u, config.ItemLocalVariable))
		})
	}
}

func TestSameLineDeclarationsSeparatedOnlyByCommentKeepWarning(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "val a = 1 /* c */ val b = 2\n")
	require.Len(t, facts.Warnings, 1)
	assert.Contains(t, facts.Warnings[0], "syntax error at")
	assert.Empty(t, facts.Declarations)
}

func TestReparseStoppedDuringCommentBlankingKeepsFirstTree(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))
	src := []byte("fun first() = 1\n/* second */ fun second() = 2\n")
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)
	require.True(t, first.RootNode().HasError())
	stopped := func([]byte, *ts.Tree) (*ts.Tree, error) { return nil, context.DeadlineExceeded }
	tree, patched, err := reparsePatched(g, first, src, stopped)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, tree)
	assert.Nil(t, patched)
	assert.True(t, first.RootNode().HasError())
}

func TestInlineCommentReparsePreservesCommentLikeLiterals(t *testing.T) {
	src := "class Literals {\n" +
		"    /** doc */ val a = \"/* keep */\"\n" +
		"    /** doc */ val b = \"\"\"/* keep */\"\"\"\n" +
		"    // /* keep */\n" +
		"    /** doc */ fun `/* keep */`(x: Boolean) = if (x) a else b\n" +
		"}\n"
	res := measure(t, src)
	require.Len(t, res.Units, 1)
	u := unitNamed(t, res, "Literals")
	assert.Equal(t, 2, count(u, config.ItemLocalVariable))
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
}

func TestSealedClassWithEightOneLineSubclassesIsMeasured(t *testing.T) {
	var b strings.Builder
	b.WriteString("package com.acme\n\nsealed class Result {\n")
	for i := range 8 {
		fmt.Fprintf(&b, "    class Case%d : Result() { val code = %d }\n", i+1, i+1)
	}
	b.WriteString("}\n")
	res := measure(t, b.String())
	require.Len(t, res.Units, 1)
	u := unitNamed(t, res, "Result")
	assert.Equal(t, []int{3, 8}, []int{u.Line, u.Col})
	assert.Equal(t, 8, count(u, config.ItemInheritance))
	assert.Equal(t, 8, count(u, config.ItemLocalVariable))
	var inheritLines []int
	for _, o := range u.Occurrences {
		if o.Item == config.ItemInheritance {
			inheritLines = append(inheritLines, o.Line)
		}
	}
	assert.Equal(t, []int{4, 5, 6, 7, 8, 9, 10, 11}, inheritLines)
}

func TestManyOneLineEnumEntriesAndTopLevelClassesAreMeasured(t *testing.T) {
	t.Run("enum with six one-line entries", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("enum class Step {\n")
		for i := range 6 {
			sep := ","
			if i == 5 {
				sep = ";"
			}
			fmt.Fprintf(&b, "    S%d { override fun id() = %d }%s\n", i+1, i+1, sep)
		}
		b.WriteString("    abstract fun id(): Int\n}\n")
		res := measure(t, b.String())
		require.Len(t, res.Units, 1)
		u := unitNamed(t, res, "Step")
		assert.Equal(t, []int{1, 6}, []int{u.Line, u.Col})
	})

	t.Run("six top-level one-line classes including UTF-8", func(t *testing.T) {
		var b strings.Builder
		for i := range 6 {
			fmt.Fprintf(&b, "class Café%d { val label = \"日本語%d\" }\n", i+1, i+1)
		}
		res := measure(t, b.String())
		require.Len(t, res.Units, 6)
		for i := range 6 {
			u := unitNamed(t, res, fmt.Sprintf("Café%d", i+1))
			assert.Equal(t, []int{i + 1, 1}, []int{u.Line, u.Col})
			assert.Equal(t, 1, count(u, config.ItemLocalVariable))
		}
	})
}

func TestManyOneLineSubclassesWithInlineCommentsAreMeasured(t *testing.T) {
	var b strings.Builder
	b.WriteString("sealed class Event {\n")
	for i := range 6 {
		fmt.Fprintf(&b, "    /** case %d */ class E%d : Event() { val v = %d }\n", i+1, i+1, i+1)
	}
	b.WriteString("}\n")
	res := measure(t, b.String())
	require.Len(t, res.Units, 1)
	u := unitNamed(t, res, "Event")
	assert.Equal(t, 6, count(u, config.ItemInheritance))
	assert.Equal(t, 6, count(u, config.ItemLocalVariable))
}

func TestReparseReusesPreviousTreeAfterFirstRound(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))

	orig := "sealed class S {\n" +
		"    class A : S() { val x = 1 }\n" +
		"    class B : S() { val x = 2 }\n" +
		"    class C : S() { val x = 3 }\n" +
		"    class D : S() { val x = 4 }\n" +
		"    class E : S() { val x = 5 }\n" +
		"}\n"
	src := []byte(orig)
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)
	require.True(t, first.RootNode().HasError())

	var reused []bool
	parse := func(patched []byte, old *ts.Tree) (*ts.Tree, error) {
		reused = append(reused, old != nil)
		return parser.Parse(patched, old), nil
	}
	tree, patched, err := reparsePatched(g, first, src, parse)
	require.NoError(t, err)
	require.NotNil(t, tree)
	defer tree.Close()
	assert.False(t, tree.RootNode().HasError())
	assert.Equal(t, orig, string(src), "the caller's source buffer stays unchanged")
	assert.True(t, first.RootNode().HasError(), "the first tree stays untouched")
	assert.NotEqual(t, orig, string(patched))
	require.Greater(t, len(reused), 1)
	assert.False(t, reused[0], "round 1 parses from scratch so first is untouched")
	for _, used := range reused[1:] {
		assert.True(t, used, "rounds 2+ reuse the edited previous tree")
	}
}

func TestReparseRoundLimitStopsBoundedlyAndKeepsSyntaxWarning(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))

	var b strings.Builder
	b.WriteString("sealed class S {\n")
	for i := range 8 {
		fmt.Fprintf(&b, "    class C%d : S() { val x = %d }\n", i+1, i+1)
	}
	b.WriteString("}\n")
	src := []byte(b.String())
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)

	rounds := 0
	parse := func(patched []byte, old *ts.Tree) (*ts.Tree, error) {
		rounds++
		return parser.Parse(patched, old), nil
	}
	tree, patched, err := reparsing{g: g, first: first, parse: parse, maxRounds: 3}.run(src)
	require.NoError(t, err)
	assert.Nil(t, tree)
	assert.Nil(t, patched)
	assert.Equal(t, 3, rounds)
	assert.Equal(t, "syntax error at 1:1", treesitter.SyntaxWarning(first.RootNode()))
}

func TestReparseErrorOnLaterRoundPropagatesAndKeepsFirst(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))

	src := []byte("sealed class S {\n    class A : S() { val x = 1 }\n    class B : S() { val x = 2 }\n}\n")
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)

	calls := 0
	parse := func(patched []byte, old *ts.Tree) (*ts.Tree, error) {
		calls++
		if calls == 2 {
			return nil, context.Canceled
		}
		return parser.Parse(patched, old), nil
	}
	tree, patched, err := reparsePatched(g, first, src, parse)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, tree)
	assert.Nil(t, patched)
	assert.True(t, first.RootNode().HasError())
}

func TestCollectPropagatesReparseDeadlineError(t *testing.T) {
	a := newTestAnalyzer(t).(*analyzer)
	src := []byte("class A { val x = 1 }\n")
	calls := 0
	run := func(ctx context.Context, s []byte, old *ts.Tree) (*ts.Tree, error) {
		calls++
		if calls == 1 {
			return a.parse(ctx, s, old)
		}
		return nil, context.DeadlineExceeded
	}
	tree, patched, err := a.parseFileWith(t.Context(), src, run)
	require.Error(t, err)
	assert.NotErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, tree)
	assert.Nil(t, patched)
	assert.Equal(t, 2, calls)
}

func TestParseAfterCloseReturnsError(t *testing.T) {
	a := newTestAnalyzer(t).(*analyzer)
	require.NoError(t, a.Close())
	_, err := a.Collect(t.Context(), analyze.CollectInput{
		Path: inlinePath, Src: []byte("class A\n"), Full: true,
	})
	require.Error(t, err)
}

func TestFileParseErrorDistinguishesCallerAndFileBudgets(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, fileParseError(canceled, treesitter.ParseBudget, context.DeadlineExceeded), context.Canceled)

	shortErr := fileParseError(t.Context(), time.Second, context.DeadlineExceeded)
	require.ErrorIs(t, shortErr, context.DeadlineExceeded)

	ownBudgetErr := fileParseError(t.Context(), treesitter.ParseBudget, context.DeadlineExceeded)
	require.Error(t, ownBudgetErr)
	require.NotErrorIs(t, ownBudgetErr, context.DeadlineExceeded)

	otherErr := errors.New("boom")
	require.ErrorIs(t, fileParseError(t.Context(), treesitter.ParseBudget, otherErr), otherErr)
}
