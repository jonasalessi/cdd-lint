package treesitter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// commented has comments before, between and after the children that sit in
// a field.
const commented = "if /* a */ (x) /* b */ {} /* c */ else /* d */ {}\n"

func TestChildrenYieldsEveryChildWithItsField(t *testing.T) {
	ifStatement := parse(t, commented).RootNode().NamedChild(0)
	var kinds, fields []string
	for child, field := range Children(ifStatement) {
		kinds = append(kinds, child.Kind())
		fields = append(fields, field)
	}
	require.Equal(t, []string{
		"if", "comment", "parenthesized_expression", "comment", "statement_block", "comment", "else_clause",
	}, kinds)
	require.Equal(t, []string{"", "", "condition", "", "consequence", "", "alternative"}, fields)
}

func TestChildrenOfALeaf(t *testing.T) {
	leaf := parse(t, "x\n").RootNode().NamedChild(0).NamedChild(0)
	for child := range Children(leaf) {
		t.Fatalf("a leaf yielded %s", child.Kind())
	}
}

func TestChildrenStopsWhenTheLoopBreaks(t *testing.T) {
	visited := 0
	for range Children(parse(t, commented).RootNode().NamedChild(0)) {
		visited++
		break
	}
	require.Equal(t, 1, visited)
}

func TestNamedChildrenInFieldAmongComments(t *testing.T) {
	ifStatement := parse(t, commented).RootNode().NamedChild(0)
	for _, field := range []string{"condition", "consequence", "alternative"} {
		kids := NamedChildrenInField(ifStatement, field)
		require.Len(t, kids, 1, field)
		require.Equal(t, ifStatement.ChildByFieldName(field).Id(), kids[0].Id(), field)
	}
	require.Len(t, NamedChildrenInField(ifStatement, ""), 6)
}
