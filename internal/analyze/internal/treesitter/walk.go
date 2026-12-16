package treesitter

import (
	"context"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// checkEvery is how many nodes the walk visits between two looks at its
// context.
const checkEvery = 1024

// Path holds what a walk keeps of the ancestors of the node it visits, the
// root of the walk first and the parent last.
type Path[F any] []F

// Up returns the frame of the ancestor i levels above the visited node, 1
// being its parent, and nil above the root of the walk.
func (p Path[F]) Up(i int) *F {
	if i < 1 || i > len(p) {
		return nil
	}
	return &p[len(p)-i]
}

// Visit is called once per node of a walk with the frames its ancestors
// left. It returns the frame the node leaves for its own descendants and
// whether the walk should descend into it. A rule that needs to know what
// encloses a node reads it from the frames, in constant time, instead of
// climbing with Node.Parent, which searches down from the root of the tree
// on every call.
type Visit[F any] func(n *ts.Node, up Path[F]) (F, bool)

// Walk visits root and every one of its descendants in document order,
// reusing cursor. The walk never leaves root's subtree: the path, not the
// cursor, decides when to stop. It also stops once ctx ends, leaving the
// rest unvisited; the caller tells by ctx.Err.
//
// Nodes handed to visit are only valid while the tree that produced them is
// open; copy out anything that has to outlive the walk.
func Walk[F any](ctx context.Context, cursor *ts.TreeCursor, root *ts.Node, visit Visit[F]) {
	cursor.Reset(*root)
	var up Path[F]
	for visited := 0; ; visited++ {
		if visited%checkEvery == 0 && ctx.Err() != nil {
			return
		}
		frame, descend := visit(cursor.Node(), up)
		if descend && cursor.GotoFirstChild() {
			up = append(up, frame)
			continue
		}
		var more bool
		if up, more = climb(cursor, up); !more {
			return
		}
	}
}

// climb moves cursor to the next node after the subtree it stands on,
// dropping the frame of every level it climbs. It reports false once no
// such node is left inside the walk.
func climb[F any](cursor *ts.TreeCursor, up Path[F]) (Path[F], bool) {
	for len(up) > 0 {
		if cursor.GotoNextSibling() {
			return up, true
		}
		cursor.GotoParent()
		up = up[:len(up)-1]
	}
	return up, false
}

// ChildBefore returns the child of parent just before child, nil when child
// is the first child of parent or not one of its children. It stands in for
// Node.PrevSibling, which searches down from the root of the tree for the
// parent on every call.
func ChildBefore(parent, child *ts.Node) *ts.Node {
	var before *ts.Node
	for i := range parent.ChildCount() {
		current := parent.Child(i)
		if current != nil && current.Id() == child.Id() {
			return before
		}
		before = current
	}
	return nil
}

// NamedChildren returns n's named children. It is meant for the small,
// bounded child lists an analyzer inspects by hand (heritage clauses,
// import clauses, top-level declarations), never for a deep traversal.
func NamedChildren(n *ts.Node) []ts.Node {
	count := n.NamedChildCount()
	out := make([]ts.Node, 0, count)
	for i := range count {
		if c := n.NamedChild(i); c != nil {
			out = append(out, *c)
		}
	}
	return out
}

// NamedChildrenInField returns n's named children that sit in the given
// field, which separates `extends Base<T>`'s one parent from its type
// arguments. An empty field takes every named child.
func NamedChildrenInField(n *ts.Node, field string) []ts.Node {
	count := n.NamedChildCount()
	out := make([]ts.Node, 0, count)
	for i := range count {
		c := n.NamedChild(i)
		if c == nil || (field != "" && n.FieldNameForNamedChild(uint32(i)) != field) {
			continue
		}
		out = append(out, *c)
	}
	return out
}

// FirstNamedChild returns n's first named child, nil when it has none.
func FirstNamedChild(n *ts.Node) *ts.Node {
	if n.NamedChildCount() == 0 {
		return nil
	}
	return n.NamedChild(0)
}

// Text returns the source text of n, empty when n is nil.
func Text(n *ts.Node, src []byte) string {
	if n == nil {
		return ""
	}
	return n.Utf8Text(src)
}
