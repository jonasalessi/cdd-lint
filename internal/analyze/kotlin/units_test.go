package kotlin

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
	res := measure(t, "package com.acme\n\nclass A\ninterface I\n"+
		"enum class E { X }\nobject O\ntypealias Ids = List<Int>\n")
	kinds := map[string]string{}
	for _, u := range res.Units {
		kinds[u.Name] = u.Kind
	}
	assert.Equal(
		t,
		map[string]string{"A": "class", "I": "interface", "E": "enum", "O": "object", "Ids": "typealias"},
		kinds,
	)
	assert.Equal(t, analyze.UnitKey{Scope: "com.acme", Name: "A"}, unitNamed(t, res, "A").Key)
}

func TestCommentBetweenModifiersAndClassReportsAtClassKeyword(t *testing.T) {
	u := unitNamed(t, measure(t, "public /* c */ class A\n"), "A")
	assert.Equal(t, []int{1, 16}, []int{u.Line, u.Col})
}

func TestNestedTypesAndCompanionsBillToTheOuterType(t *testing.T) {
	res := measure(t, "class Outer {\n    class Inner {\n        fun f(a: Boolean) { if (a) { } }\n    }\n"+
		"    companion object {\n        fun g(b: Boolean) { if (b) { } }\n    }\n}\n")
	require.Len(t, res.Units, 1)
	assert.Equal(t, 2, count(res.Units[0], config.ItemConditionalBranch))
}

func TestTopLevelFunctionsAndPropertiesShareTheOutsideTypesUnit(t *testing.T) {
	res := measure(t, "class A\n\nfun f(a: Boolean) { if (a) { } }\n\nval rate = 3\n")
	u := unitNamed(t, res, inlinePath+" (outside types)")
	assert.Equal(t, analyze.UnitKindOutsideTypes, u.Kind)
	assert.Equal(t, []int{3, 1}, []int{u.Line, u.Col})
	assert.Equal(t, 1, count(u, config.ItemConditionalBranch))
	assert.Equal(t, 1, count(u, config.ItemLocalVariable), "the top-level val")
}

func TestTopLevelValWithALambdaIsMeasured(t *testing.T) {
	u := outside(t, "val sign = { x: Int -> if (x > 0) 1 else -1 }\n")
	assert.Equal(t, 2, count(u, config.ItemConditionalBranch))
}

func TestExtensionFunctionIsOutsideTypes(t *testing.T) {
	res := measure(t, "class Order\n\nfun Order.total(n: Int) = if (n > 0) n else 0\n")
	assert.Equal(t, 0, count(unitNamed(t, res, "Order"), config.ItemConditionalBranch))
	assert.Equal(t, 2, count(unitNamed(t, res, inlinePath+" (outside types)"), config.ItemConditionalBranch))
}

func TestCommentsAndAFileAnnotationMakeNoOutsideUnit(t *testing.T) {
	res := measure(t, "// header\n@file:JvmName(\"Billing\")\npackage a\n\n/* about A */\nclass A\n")
	assert.Len(t, res.Units, 1)
}

func TestFileWithOnlyTypesHasNoOutsideUnit(t *testing.T) {
	res := measure(t, "package a\n\nimport b.C\n\nclass A\n")
	assert.Len(t, res.Units, 1)
}

func TestFileModeMakesOneUnitPerFile(t *testing.T) {
	res := measureIn(
		t,
		config.UnitFile,
		"class A {\n    fun f(a: Boolean) { if (a) { } }\n}\nfun g(b: Boolean) { if (b) { } }\n",
	)
	require.Len(t, res.Units, 1)
	assert.Equal(t, inlinePath, res.Units[0].Name)
	assert.Equal(t, analyze.UnitKindFile, res.Units[0].Kind)
	assert.Equal(t, 2, count(res.Units[0], config.ItemConditionalBranch))
}

func TestDeclarationPassReadsTopLevelNames(t *testing.T) {
	a := newTestAnalyzer(t)
	facts, err := a.Collect(t.Context(), analyze.CollectInput{
		Path: inlinePath, Src: []byte("package com.acme\n\nclass A\nfun f() = 1\nval rate = 3\n"),
	})
	require.NoError(t, err)
	assert.Nil(t, facts.Private)
	assert.Equal(t, []analyze.Declaration{
		{Scope: "com.acme", Name: "A", Kind: analyze.DeclType, Ref: unitClass},
		{Scope: "com.acme", Name: "f", Kind: analyze.DeclFunction},
		{Scope: "com.acme", Name: "rate", Kind: analyze.DeclConstant},
	}, facts.Declarations)
}

func TestDeclarationsRecordEveryMemberTypeUnderItsTopLevelType(t *testing.T) {
	a := newTestAnalyzer(t)
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: inlinePath, Src: []byte("package com.acme\n\n" +
		"class A {\n    interface B {\n        object C\n    }\n    companion object\n" +
		"    fun f() {\n        class Local\n    }\n}\n" +
		"enum class E {\n    X;\n    class Inner\n}\n" +
		"object O {\n    object P\n}\nclass K {\n    companion object Named\n}\n")})
	require.NoError(t, err)
	assert.Equal(t, []analyze.Declaration{
		{Scope: "com.acme", Name: "A", Kind: analyze.DeclType, Ref: unitClass},
		{Scope: "com.acme", Name: "A.B", Kind: jvm.DeclNested, Ref: unitInterface},
		{Scope: "com.acme", Name: "A.B.C", Kind: jvm.DeclNested, Ref: unitObject},
		{Scope: "com.acme", Name: "A.Companion", Kind: jvm.DeclNested, Ref: unitObject},
		{Scope: "com.acme", Name: "E", Kind: analyze.DeclType, Ref: unitEnum},
		{Scope: "com.acme", Name: "E.Inner", Kind: jvm.DeclNested, Ref: unitClass},
		{Scope: "com.acme", Name: "O", Kind: analyze.DeclType, Ref: unitObject},
		{Scope: "com.acme", Name: "O.P", Kind: jvm.DeclNested, Ref: unitObject},
		{Scope: "com.acme", Name: "K", Kind: analyze.DeclType, Ref: unitClass},
		{Scope: "com.acme", Name: "K.Named", Kind: jvm.DeclNested, Ref: unitObject},
	}, facts.Declarations, "an enum entry is not a type, and a local class has no name outside its function")
}

func TestSyntaxErrorLeavesAWarningAndNoUnits(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "package a\n\nclass A {\n    fun f( {\n}\n")
	require.Len(t, facts.Warnings, 1)
	assert.Equal(t, "syntax error at 3:9", facts.Warnings[0], "at the first error, not the start of the file")
	assert.Empty(t, resolve(t, a, facts, config.UnitType).Units)
}

func TestCollectOfAStoppedRunIsAnErrorNamingTheFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := newTestAnalyzer(t).Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte("class A")})
	require.ErrorIs(t, err, context.Canceled)
	assert.Contains(t, err.Error(), inlinePath)
}

func TestOtherExtensionIsAnError(t *testing.T) {
	_, err := newTestAnalyzer(t).Collect(t.Context(), analyze.CollectInput{Path: "A.java", Src: []byte("class A {}")})
	assert.Error(t, err)
}

func TestResolveStopsOnceItsContextEnds(t *testing.T) {
	a := newTestAnalyzer(t)
	facts := collect(t, a, "package com.acme\n\nimport com.acme.shared.Money\n\nclass Invoice(val total: Money)\n")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := a.Resolve(ctx, facts, analyze.ResolveContext{Mode: config.UnitType})

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got.Units, "a resolve cut short reports nothing")
}
