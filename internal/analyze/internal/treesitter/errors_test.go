package treesitter

import (
	"testing"

	"github.com/stretchr/testify/require"
	ktbind "github.com/tree-sitter-grammars/tree-sitter-kotlin/bindings/go"
	ts "github.com/tree-sitter/go-tree-sitter"
)

func TestFirstErrorNode(t *testing.T) {
	tree := parse(t, "class A {}\nclass {\n")
	root := tree.RootNode()
	require.True(t, root.HasError())
	n := FirstErrorNode(root)
	require.NotNil(t, n)
	line, _ := Position(n)
	require.Equal(t, 2, line)
	require.Equal(t, SyntaxError+" at 2:1", SyntaxWarning(root))
}

func TestFirstErrorNodeOfACleanTree(t *testing.T) {
	tree := parse(t, "class A {}\n")
	root := tree.RootNode()
	require.Nil(t, FirstErrorNode(root))
	require.Equal(t, SyntaxError+" at 1:1", SyntaxWarning(root),
		"a root flagged with no error node falls back to the start of the file")
}

// TestFirstErrorNodeOfAHiddenMissingToken: the Kotlin grammar misses a
// hidden token in this one-line interface body, so no ERROR or MISSING node
// shows, and the body that holds it is reported instead of the file start.
func TestFirstErrorNodeOfAHiddenMissingToken(t *testing.T) {
	p := ts.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(ts.NewLanguage(ktbind.Language())))
	tree := p.Parse([]byte("package a\n\ninterface S { fun save(i: Int) }\n"), nil)
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	require.True(t, root.HasError())
	require.Equal(t, SyntaxError+" at 3:13", SyntaxWarning(root))
}
