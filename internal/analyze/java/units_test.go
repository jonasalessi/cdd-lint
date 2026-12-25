package java

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestEachTopLevelTypeIsAUnitWithItsKind(t *testing.T) {
	res := measure(t, "package com.acme;\nclass A {}\ninterface I {}\n"+
		"enum E { X }\nrecord R(int x) {}\n@interface N {}\n")
	kinds := map[string]string{}
	for _, u := range res.Units {
		kinds[u.Name] = u.Kind
	}
	assert.Equal(
		t,
		map[string]string{"A": "class", "I": "interface", "E": "enum", "R": "record", "N": "annotation"},
		kinds,
	)
	assert.Equal(t, analyze.UnitKey{Scope: "com.acme", Name: "A"}, unitNamed(t, res, "A").Key)
}

func TestTypeUnitIsReportedAtItsKeyword(t *testing.T) {
	u := unitNamed(t, measure(t, "\n@Deprecated\npublic class A {}\n"), "A")
	assert.Equal(t, []int{3, 8}, []int{u.Line, u.Col})
}

func TestCommentAfterPackageAndBetweenModifiersAndClass(t *testing.T) {
	u := unitNamed(t, measure(t, "package /* c */ com.acme;\npublic /* c */ class A {}\n"), "A")
	assert.Equal(t, analyze.UnitKey{Scope: "com.acme", Name: "A"}, u.Key)
	assert.Equal(t, []int{2, 16}, []int{u.Line, u.Col})
}

func TestNestedAndAnonymousTypesBillToTheOuterType(t *testing.T) {
	res := measure(t, "class Outer {\n static class Inner { void f(boolean a) { if (a) { } } }\n"+
		" Runnable r() { return new Runnable() { public void run() { if (true) { } } }; }\n}\n")
	require.Len(t, res.Units, 1)
	assert.Equal(t, 2, count(res.Units[0], config.ItemConditionalBranch))
}

func TestCompactSourceCodeIsOneOutsideTypesUnit(t *testing.T) {
	res := measure(
		t,
		"void main() { if (a) { } }\nString name = \"x\";\nint g() { return b ? 1 : 2; }\nclass Helper {}\n",
	)
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, analyze.UnitKindOutsideTypes, u.Kind)
	assert.Equal(t, []int{1, 1}, []int{u.Line, u.Col})
	assert.Equal(t, 1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, 1, count(u, config.ItemConditionalExpression))
	assert.Len(t, res.Units, 2)
}

func TestFileWithOnlyTypesHasNoOutsideUnit(t *testing.T) {
	res := measure(t, "package a;\nimport java.util.List;\nclass A {}\n")
	assert.Len(t, res.Units, 1)
}

func TestCommentsAndAModuleDeclarationMakeNoOutsideUnit(t *testing.T) {
	cases := map[string]int{
		"// header\npackage a;\n/* about A */\nclass A {}\n": 1,
		"/** module-info */\nmodule a.b {}\n":                0,
	}
	for src, units := range cases {
		assert.Len(t, measure(t, src).Units, units, src)
	}
}

func TestFileModeMakesOneUnitPerFile(t *testing.T) {
	res := measureIn(
		t,
		config.UnitFile,
		"class A { void f(boolean a) { if (a) { } } }\nclass B { void g(boolean b) { if (b) { } } }\n",
	)
	require.Len(t, res.Units, 1)
	u := res.Units[0]
	assert.Equal(t, inlinePath, u.Name)
	assert.Equal(t, analyze.UnitKindFile, u.Kind)
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
}

func TestOccurrencesNameTheirFile(t *testing.T) {
	u := inClass(t, "void f(boolean a) { if (a) { } }")
	require.NotEmpty(t, u.Occurrences)
	assert.Equal(t, inlinePath, u.Occurrences[0].Path)
}

func TestDeclarationPassReadsTypesOnly(t *testing.T) {
	a := newTestAnalyzer(t)
	facts, err := a.Collect(t.Context(), analyze.CollectInput{
		Path: inlinePath, Src: []byte("package com.acme;\nclass A { }\nenum E { X }\n"),
	})
	require.NoError(t, err)
	assert.Nil(t, facts.Private)
	assert.Equal(t, []analyze.Declaration{
		{Scope: "com.acme", Name: "A", Kind: analyze.DeclType, Ref: unitClass},
		{Scope: "com.acme", Name: "E", Kind: analyze.DeclType, Ref: unitEnum},
	}, facts.Declarations)
}

func TestDeclarationsRecordEveryMemberTypeUnderItsTopLevelType(t *testing.T) {
	a := newTestAnalyzer(t)
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: inlinePath, Src: []byte("package com.acme;\n" +
		"class A { static class B { interface C { } } void f() { class Local { } } }\n" +
		"enum E { X; record R(int x) { } }\n@interface N { enum Level { LOW } }\n")})
	require.NoError(t, err)
	assert.Equal(t, []analyze.Declaration{
		{Scope: "com.acme", Name: "A", Kind: analyze.DeclType, Ref: unitClass},
		{Scope: "com.acme", Name: "A.B", Kind: jvm.DeclNested, Ref: unitClass},
		{Scope: "com.acme", Name: "A.B.C", Kind: jvm.DeclNested, Ref: unitInterface},
		{Scope: "com.acme", Name: "E", Kind: analyze.DeclType, Ref: unitEnum},
		{Scope: "com.acme", Name: "E.R", Kind: jvm.DeclNested, Ref: unitRecord},
		{Scope: "com.acme", Name: "N", Kind: analyze.DeclType, Ref: unitAnnotation},
		{Scope: "com.acme", Name: "N.Level", Kind: jvm.DeclNested, Ref: unitEnum},
	}, facts.Declarations, "a local class has no name outside its method")
}

func TestSyntaxErrorLeavesAWarningAndNoUnits(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "class A { void f( }\n")
	require.Len(t, facts.Warnings, 1)
	assert.Equal(t, "syntax error at 1:11", facts.Warnings[0], "at the first error, not the start of the file")
	assert.Empty(t, resolve(t, a, facts, config.UnitType).Units)
}

func TestCollectOfAStoppedRunIsAnErrorNamingTheFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := newTestAnalyzer(t).Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte("class A {}")})
	require.ErrorIs(t, err, context.Canceled)
	assert.Contains(t, err.Error(), inlinePath)
}

func TestOtherExtensionIsAnError(t *testing.T) {
	_, err := newTestAnalyzer(t).Collect(t.Context(), analyze.CollectInput{Path: "A.kt", Src: []byte("class A")})
	assert.Error(t, err)
}

func TestResolveStopsOnceItsContextEnds(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "package com.acme;\n\nimport com.acme.shared.Money;\n\nclass Invoice { Money total; }\n")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := a.Resolve(ctx, facts, analyze.ResolveContext{Mode: config.UnitType})

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got.Units, "a resolve cut short reports nothing")
}
