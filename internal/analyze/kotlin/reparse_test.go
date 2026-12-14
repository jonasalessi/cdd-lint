package kotlin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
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
	assert.Len(t, a.Resolve(facts, analyze.ResolveContext{Mode: config.UnitType}).Units, 1)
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
