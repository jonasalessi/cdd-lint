package kotlin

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

// expressionRefs returns every member-access reference in facts.
func expressionRefs(t *testing.T, facts analyze.Facts) []jvm.Ref {
	t.Helper()
	file, ok := facts.Private.(*jvm.File)
	require.True(t, ok, "a full Collect keeps the file")
	var out []jvm.Ref
	for _, seg := range file.Segments {
		for _, ref := range seg.Refs {
			if ref.Form == jvm.FormExpression {
				out = append(out, ref)
			}
		}
	}
	return out
}

// segmentsOf returns the segments of every reference in refs.
func segmentsOf(refs []jvm.Ref) [][]string {
	var out [][]string
	for _, ref := range refs {
		out = append(out, ref.Segments)
	}
	return out
}

// returning is a class whose function returns expr.
func returning(expr string) string {
	return "class A {\n    fun f() = " + expr + "\n}\n"
}

// dottedNameOf returns a dotted name of n segments.
func dottedNameOf(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("s%d", i)
	}
	return names
}

func TestASafeCallEndsTheDottedNameAtItsAccess(t *testing.T) {
	refs := expressionRefs(t, collect(t, newTestAnalyzer(t), returning("Plan.GOLD?.label.size")))
	require.Len(t, refs, 1)
	assert.Equal(t, []string{"Plan", "GOLD"}, refs[0].Segments)
	assert.Equal(t, 31, refs[0].At.EndCol, "the name ends with the access holding `?.`")
}

func TestAChainInsideAnotherReceiverIsItsOwnReference(t *testing.T) {
	cases := map[string]string{
		"parenthesized": "(Plan.GOLD).label",
		"call argument": "use(Plan.GOLD).label",
	}
	for name, expr := range cases {
		t.Run(name, func(t *testing.T) {
			facts := collect(t, newTestAnalyzer(t), returning(expr))
			assert.Equal(t, [][]string{{"Plan", "GOLD"}}, segmentsOf(expressionRefs(t, facts)))
		})
	}
}

func TestADottedNameAtTheCapKeepsEverySegment(t *testing.T) {
	names := dottedNameOf(jvm.MaxChainSegments)
	facts := collect(t, newTestAnalyzer(t), returning(strings.Join(names, ".")))
	assert.Equal(t, [][]string{names}, segmentsOf(expressionRefs(t, facts)))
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
