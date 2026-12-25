package treesitter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// commented has comments before, between and after the children that sit in
// a field.
const commented = "if /* a */ (x) /* b */ {} /* c */ else /* d */ {}\n"

func TestChildrenYieldsEveryChildInOrder(t *testing.T) {
	ifStatement := parse(t, commented).RootNode().NamedChild(0)
	var kinds []string
	for child := range Children(ifStatement) {
		kinds = append(kinds, child.Kind())
	}
	require.Equal(t, []string{
		"if", "comment", "parenthesized_expression", "comment", "statement_block", "comment", "else_clause",
	}, kinds)
}

func TestChildrenYieldsEveryChildOfAWideNode(t *testing.T) {
	root := parse(t, strings.Repeat("/* c */\n", maxIndexed)+"x;\n").RootNode()
	var kinds []string
	for child := range Children(root) {
		kinds = append(kinds, child.Kind())
	}
	require.Len(t, kinds, maxIndexed+1)
	require.Equal(t, "comment", kinds[0])
	require.Equal(t, "expression_statement", kinds[maxIndexed])
}

func TestChildrenOfALeaf(t *testing.T) {
	leaf := parse(t, "x\n").RootNode().NamedChild(0).NamedChild(0)
	for child := range Children(leaf) {
		t.Fatalf("a leaf yielded %s", child.Kind())
	}
}

func TestChildrenStopsWhenTheLoopBreaks(t *testing.T) {
	sources := map[string]string{"narrow": "x;\ny;\n", "wide": strings.Repeat("x;\n", maxIndexed+1)}
	for name, src := range sources {
		t.Run(name, func(t *testing.T) {
			visited := 0
			for range Children(parse(t, src).RootNode()) {
				visited++
				break
			}
			require.Equal(t, 1, visited)
		})
	}
}

func TestNamedChildrenInFieldAmongComments(t *testing.T) {
	ifStatement := parse(t, commented).RootNode().NamedChild(0)
	for _, field := range []string{"condition", "consequence", "alternative"} {
		kids := NamedChildrenInField(ifStatement, field)
		require.Len(t, kids, 1, field)
		require.Equal(t, ifStatement.ChildByFieldName(field).Id(), kids[0].Id(), field)
	}
	require.Len(t, NamedChildrenInField(ifStatement, ""), 3)
}
