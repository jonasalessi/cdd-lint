package treesitter

import (
	"iter"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// maxIndexed is the most children read by index, which costs less than
// opening a cursor for them.
const maxIndexed = 16

// Children yields n's direct children in order. It reads a wide list with a
// cursor: Node.Child and Node.NamedChild scan from the first child on every
// call, which makes a loop over them quadratic in the number of children.
func Children(n *ts.Node) iter.Seq[*ts.Node] {
	return func(yield func(*ts.Node) bool) {
		if n == nil {
			return
		}
		if count := n.ChildCount(); count <= maxIndexed {
			eachIndexed(n, count, yield)
			return
		}
		eachChild(n, func(cursor *ts.TreeCursor) bool { return yield(cursor.Node()) })
	}
}

func eachIndexed(n *ts.Node, count uint, yield func(*ts.Node) bool) {
	for i := range count {
		if !yield(n.Child(i)) {
			return
		}
	}
}

// childrenInField is Children limited to the children that sit in field.
func childrenInField(n *ts.Node, field string) iter.Seq[*ts.Node] {
	return func(yield func(*ts.Node) bool) {
		eachChild(n, func(cursor *ts.TreeCursor) bool {
			return cursor.FieldName() != field || yield(cursor.Node())
		})
	}
}

// eachChild stands a cursor on each of n's children in turn, until visit
// returns false.
func eachChild(n *ts.Node, visit func(*ts.TreeCursor) bool) {
	if n == nil {
		return
	}
	cursor := n.Walk()
	defer cursor.Close()
	for more := cursor.GotoFirstChild(); more; more = cursor.GotoNextSibling() {
		if !visit(cursor) {
			return
		}
	}
}
