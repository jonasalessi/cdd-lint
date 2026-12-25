package treesitter

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// TestWalkStaysInsideItsRoot walks a subtree in the middle of a file and
// checks it visits every descendant once, in document order, and nothing
// outside the subtree.
func TestWalkStaysInsideItsRoot(t *testing.T) {
	tree := parse(t, "class A {}\nfunction f(a: number) { return a; }\nclass B {}\n")
	root := tree.RootNode()
	fn := root.NamedChild(1)
	require.Equal(t, "function_declaration", fn.Kind())

	cursor := root.Walk()
	defer cursor.Close()
	var kinds []string
	Walk(context.Background(), cursor, fn, func(n *ts.Node, _ Path[none]) (none, bool) {
		kinds = append(kinds, n.Kind())
		return none{}, true
	})
	require.Equal(t, "function_declaration", kinds[0])
	require.Contains(t, kinds, "return_statement")
	require.NotContains(t, kinds, "class_declaration")
	require.NotContains(t, kinds, "program")
}

// none is the frame of a walk that keeps nothing of the ancestors.
type none struct{}

// TestWalkHandsEachNodeTheFramesOfItsAncestors keeps the kind of every node
// as its frame and checks each node receives the kinds of its ancestors up
// to the root of the walk, its parent's last.
func TestWalkHandsEachNodeTheFramesOfItsAncestors(t *testing.T) {
	tree := parse(t, "class A {}\nfunction f(a: number) { if (a) { return [a]; } }\n")
	fn := tree.RootNode().NamedChild(1)
	cursor := fn.Walk()
	defer cursor.Close()
	Walk(context.Background(), cursor, fn, func(n *ts.Node, up Path[string]) (string, bool) {
		require.Equal(t, ancestorKinds(n, fn), strings.Join(up, "/"), "ancestors of %s", n.Kind())
		return n.Kind(), true
	})
}

// ancestorKinds lists the kinds from root down to the parent of n, climbing
// the tree the slow way.
func ancestorKinds(n, root *ts.Node) string {
	var kinds []string
	for p := n; p.Id() != root.Id(); {
		p = p.Parent()
		kinds = append([]string{p.Kind()}, kinds...)
	}
	return strings.Join(kinds, "/")
}

func TestPathUp(t *testing.T) {
	up := Path[string]{"root", "grandparent", "parent"}
	require.Equal(t, "parent", *up.Up(1))
	require.Equal(t, "grandparent", *up.Up(2))
	require.Equal(t, "root", *up.Up(3))
	require.Nil(t, up.Up(4), "above the root of the walk")
	require.Nil(t, up.Up(0))
	require.Nil(t, Path[string]{}.Up(1))
}

// TestWalkStopsOnceTheContextEnds visits nothing under a context that has
// already ended, and stops within checkEvery nodes of one that ends during
// the walk.
func TestWalkStopsOnceTheContextEnds(t *testing.T) {
	tree := parse(t, strings.Repeat("f(a, b);\n", checkEvery))
	root := tree.RootNode()
	cursor := root.Walk()
	defer cursor.Close()
	ctx, cancel := context.WithCancel(context.Background())
	visited := 0
	Walk(ctx, cursor, root, func(*ts.Node, Path[none]) (none, bool) {
		visited++
		if visited == 10 {
			cancel()
		}
		return none{}, true
	})
	require.Equal(t, checkEvery, visited)

	visited = 0
	Walk(ctx, cursor, root, func(*ts.Node, Path[none]) (none, bool) { visited++; return none{}, true })
	require.Zero(t, visited)
}

func TestChildBefore(t *testing.T) {
	tree := parse(t, "if (x) {} else /* c */ {}\n")
	ifStatement := tree.RootNode().NamedChild(0)
	elseClause := ifStatement.ChildByFieldName("alternative")
	body := elseClause.NamedChild(elseClause.NamedChildCount() - 1)
	comment := elseClause.NamedChild(0)
	require.Equal(t, "comment", comment.Kind())
	require.Equal(t, "else", ChildBefore(elseClause, body).Kind(), "comments before body are skipped")
	require.Equal(t, "else", ChildBefore(elseClause, comment).Kind())
	require.Equal(t, "statement_block", ChildBefore(ifStatement, elseClause).Kind())
	require.Nil(t, ChildBefore(ifStatement, ifStatement.Child(0)), "the first child")
	require.Nil(t, ChildBefore(ifStatement, body), "a grandchild")

	leading := parse(t, "/* c */ class A {}\n").RootNode()
	require.Nil(t, ChildBefore(leading, FirstNamedChild(leading)), "only comments precede the first child")
}

// TestWalkDoesNotDescendWhenAsked skips the subtree of a node whose visit
// returns false and carries on with its siblings.
func TestWalkDoesNotDescendWhenAsked(t *testing.T) {
	tree := parse(t, "function f() { return 1; }\nclass B {}\n")
	root := tree.RootNode()
	cursor := root.Walk()
	defer cursor.Close()
	var kinds []string
	Walk(context.Background(), cursor, root, func(n *ts.Node, _ Path[none]) (none, bool) {
		kinds = append(kinds, n.Kind())
		return none{}, n.Kind() != "function_declaration"
	})
	require.NotContains(t, kinds, "return_statement")
	require.Contains(t, kinds, "class_declaration")
}

// TestWalkReusesTheCursor runs two walks through one cursor, which is how an
// analyzer measures every unit of a file.
func TestWalkReusesTheCursor(t *testing.T) {
	tree := parse(t, "class A { m() { if (x) {} } }\nclass B { if (y) {} }\n")
	root := tree.RootNode()
	cursor := root.Walk()
	defer cursor.Close()
	for _, child := range NamedChildren(root) {
		unit := child
		visited := 0
		Walk(
			context.Background(),
			cursor,
			&unit,
			func(*ts.Node, Path[none]) (none, bool) { visited++; return none{}, true },
		)
		require.Positive(t, visited)
	}
}

func TestNamedChildren(t *testing.T) {
	tree := parse(t, "/* a */ class A {}\n// b\nclass B {}\n")
	kids := NamedChildren(tree.RootNode())
	require.Len(t, kids, 2, "comments are skipped")
	require.Equal(t, "class_declaration", kids[0].Kind())
	require.Equal(t, "class_declaration", kids[1].Kind())
	require.Len(t, NamedChildren(&kids[0]), 2, "the name and the body; the `class` keyword is anonymous")
	require.Empty(t, NamedChildren(kids[0].NamedChild(0)), "an identifier is a leaf")

	wide := parse(t, strings.Repeat("/* c */\n", maxIndexed+1)+"class W {}\n").RootNode()
	wideKids := NamedChildren(wide)
	require.Len(t, wideKids, 1)
	require.Equal(t, "class_declaration", wideKids[0].Kind())
	require.Nil(t, NamedChildren(nil))
}

func TestNamedChildrenInField(t *testing.T) {
	tree := parse(t, "class A extends Base<T> {}\n")
	class := tree.RootNode().NamedChild(0)
	var heritage *ts.Node
	for _, c := range NamedChildren(class) {
		if c.Kind() == "class_heritage" {
			n := c
			heritage = &n
		}
	}
	require.NotNil(t, heritage)
	extends := heritage.NamedChild(0)
	require.Equal(t, "extends_clause", extends.Kind())
	require.Len(t, NamedChildrenInField(extends, ""), 2, "the parent and its type arguments")
	require.Len(t, NamedChildrenInField(extends, "value"), 1)
	require.Equal(t, "Base", NamedChildrenInField(extends, "value")[0].Utf8Text([]byte("class A extends Base<T> {}\n")))
	require.Nil(t, NamedChildrenInField(nil, "value"))
	for range childrenInField(nil, "value") {
		t.Fatal("nil node must yield no children")
	}
}

func TestFirstNamedChildAndText(t *testing.T) {
	src := "/* a */ class A {}\n"
	tree := parse(t, src)
	root := tree.RootNode()
	first := FirstNamedChild(root)
	require.NotNil(t, first)
	require.Equal(t, "class A {}", Text(first, []byte(src)))
	require.Nil(t, FirstNamedChild(first.ChildByFieldName("name")))
	require.Nil(t, FirstNamedChild(parse(t, "/* only a comment */\n").RootNode()))
	require.Nil(t, FirstNamedChild(nil))
	require.Empty(t, Text(nil, []byte(src)))

	wide := parse(t, strings.Repeat("/* c */\n", maxIndexed+1)+"class W {}\n").RootNode()
	require.Equal(t, "class_declaration", FirstNamedChild(wide).Kind())
}

func TestLastNamedChild(t *testing.T) {
	src := "class A {}\nclass B {}\n/* trailing */\n"
	root := parse(t, src).RootNode()
	require.Equal(t, "comment", root.NamedChild(root.NamedChildCount()-1).Kind(), "trailing child is a comment")
	last := LastNamedChild(root)
	require.NotNil(t, last)
	require.Equal(t, "class B {}", Text(last, []byte(src)))
	require.Nil(t, LastNamedChild(last.ChildByFieldName("name")))
	require.Nil(t, LastNamedChild(parse(t, "/* only a comment */\n").RootNode()))
	require.Nil(t, LastNamedChild(nil))

	wideSrc := "class A {}\nclass W {}\n" + strings.Repeat("/* c */\n", maxIndexed+1)
	wide := parse(t, wideSrc).RootNode()
	require.Equal(t, "class W {}", Text(LastNamedChild(wide), []byte(wideSrc)))
}
