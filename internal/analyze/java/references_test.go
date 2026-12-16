package java

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
)

// expressionRefs returns the segments of every member-access reference in
// facts.
func expressionRefs(t *testing.T, facts analyze.Facts) [][]string {
	t.Helper()
	return refsOf(t, facts, jvm.FormExpression)
}

// typeRefs returns the segments of every type reference in facts.
func typeRefs(t *testing.T, facts analyze.Facts) [][]string {
	t.Helper()
	return refsOf(t, facts, jvm.FormType)
}

// refsOf returns the segments of every reference of form in facts.
func refsOf(t *testing.T, facts analyze.Facts, form jvm.Form) [][]string {
	t.Helper()
	file, ok := facts.Private.(*jvm.File)
	require.True(t, ok, "a full Collect keeps the file")
	var out [][]string
	for _, seg := range file.Segments {
		for _, ref := range seg.Refs {
			if ref.Form == form {
				out = append(out, ref.Segments)
			}
		}
	}
	return out
}

// supersOf returns the segments of every superclass in facts.
func supersOf(t *testing.T, facts analyze.Facts) [][]string {
	t.Helper()
	file, ok := facts.Private.(*jvm.File)
	require.True(t, ok, "a full Collect keeps the file")
	var out [][]string
	for _, seg := range file.Segments {
		for _, ref := range seg.Supers {
			out = append(out, ref.Segments)
		}
	}
	return out
}

// declaring is a class with one field of type name.
func declaring(name string) string {
	return "class A { " + name + " v; }\n"
}

// returning is a class whose method returns expr.
func returning(expr string) string {
	return "class A { Object f() { return " + expr + "; } }\n"
}

// dottedNameOf returns a dotted name of n segments.
func dottedNameOf(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("s%d", i)
	}
	return names
}

func TestAChainInsideAnotherReceiverIsItsOwnReference(t *testing.T) {
	cases := map[string]string{
		"parenthesized": "(Plan.GOLD).label",
		"call argument": "use(Plan.GOLD).label",
	}
	for name, expr := range cases {
		t.Run(name, func(t *testing.T) {
			facts := collect(t, newTestAnalyzer(t), returning(expr))
			assert.Equal(t, [][]string{{"Plan", "GOLD"}}, expressionRefs(t, facts))
		})
	}
}

func TestADottedNameAtTheCapKeepsEverySegment(t *testing.T) {
	names := dottedNameOf(jvm.MaxChainSegments)
	facts := collect(t, newTestAnalyzer(t), returning(strings.Join(names, ".")))
	assert.Equal(t, [][]string{names}, expressionRefs(t, facts))
}

func TestADottedNamePastTheCapRecordsNoReference(t *testing.T) {
	names := dottedNameOf(jvm.MaxChainSegments + 1)
	facts := collect(t, newTestAnalyzer(t), returning(strings.Join(names, ".")))
	assert.Empty(t, expressionRefs(t, facts))
}

func TestALongDottedNameIsReadBeforeAShortDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	src := returning("a" + strings.Repeat(".b", 40_000))
	facts, err := newTestAnalyzer(t).Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true})
	require.NoError(t, err)
	require.NoError(t, ctx.Err(), "Collect must return before the deadline")
	assert.Empty(t, expressionRefs(t, facts))
}

func TestAQualifiedTypeNameIsOneReferenceWithEverySegment(t *testing.T) {
	cases := map[string]struct {
		src  string
		want [][]string
	}{
		"package":     {declaring("com.acme.Money"), [][]string{{"com", "acme", "Money"}}},
		"nested type": {declaring("Outer.Inner"), [][]string{{"Outer", "Inner"}}},
		"type annotation": {
			declaring("java.util.@Deprecated List"),
			[][]string{{"java", "util", "List"}, {"Deprecated"}},
		},
		"generic qualifier": {declaring("Outer<String>.Inner"), [][]string{{"Inner"}, {"Outer"}, {"String"}}},
		"generic argument": {
			declaring("java.util.List<com.acme.Money>"),
			[][]string{{"java", "util", "List"}, {"com", "acme", "Money"}},
		},
		"type parameter": {
			"class Box<T extends com.acme.Node> { T value; }\n",
			[][]string{{"com", "acme", "Node"}, {"T"}},
		},
		"annotation name":      {"@com.acme.Audited class A { }\n", [][]string{{"com", "acme", "Audited"}}},
		"annotated type param": {"class Box<@Ann T> { T v; }\n", [][]string{{"Ann"}, {"T"}, {"T"}}},
		"comment inside":       {declaring("a.b /* x */ .C"), [][]string{{"a", "b", "C"}}},
		"generic annotated": {
			declaring("Outer<String>.@Ann Inner"),
			[][]string{{"Inner"}, {"Outer"}, {"String"}, {"Ann"}},
		},
		"qualified new": {returning("new com.acme.Money()"), [][]string{{"Object"}, {"com", "acme", "Money"}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, typeRefs(t, collect(t, newTestAnalyzer(t), tc.src)))
		})
	}
}

func TestAQualifiedSuperclassKeepsEverySegment(t *testing.T) {
	facts := collect(t, newTestAnalyzer(t), "class A extends com.acme.Base<String> { }\n")
	assert.Equal(t, [][]string{{"com", "acme", "Base"}}, supersOf(t, facts))
}

func TestAQualifiedTypeNameAtTheCapKeepsEverySegment(t *testing.T) {
	names := dottedNameOf(jvm.MaxChainSegments)
	facts := collect(t, newTestAnalyzer(t), declaring(strings.Join(names, ".")))
	assert.Equal(t, [][]string{names}, typeRefs(t, facts))
}

func TestAQualifiedTypeNamePastTheCapRecordsNoReference(t *testing.T) {
	names := dottedNameOf(jvm.MaxChainSegments + 1)
	facts := collect(t, newTestAnalyzer(t), declaring(strings.Join(names, ".")))
	assert.Empty(t, typeRefs(t, facts))
}

func TestALongQualifiedTypeNameIsReadBeforeAShortDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	src := declaring("a" + strings.Repeat(".b", 40_000))
	facts, err := newTestAnalyzer(t).Collect(ctx, analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true})
	require.NoError(t, err)
	require.NoError(t, ctx.Err(), "Collect must return before the deadline")
	assert.Empty(t, typeRefs(t, facts))
}
