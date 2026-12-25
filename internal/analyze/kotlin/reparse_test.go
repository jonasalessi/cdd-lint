package kotlin

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"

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

func TestReparseStoppedByTheRunGivesNoTreeAndKeepsTheFirst(t *testing.T) {
	g := sharedGrammar()
	parser := ts.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(g.lang))
	src := []byte("class R { val x = 1 }\n")
	first := parser.Parse(src, nil)
	t.Cleanup(first.Close)
	require.True(t, first.RootNode().HasError(), "the pinned grammar rejects the one-line body")
	stopped := func([]byte) (*ts.Tree, error) { return nil, context.DeadlineExceeded }
	tree, patched := reparsePatched(g, first, src, stopped)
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
	stopped := func([]byte) (*ts.Tree, error) { return nil, context.DeadlineExceeded }
	tree, patched := reparsePatched(g, first, src, stopped)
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
