package treesitter

import (
	"iter"

	ts "github.com/tree-sitter/go-tree-sitter"
)

// Children yields n's direct children in order, each with the name of the
// field it sits in, empty outside any field. It reads them with a cursor:
// Node.Child and Node.NamedChild scan from the first child on every call,
// which makes a loop over them quadratic in the number of children.
func Children(n *ts.Node) iter.Seq2[*ts.Node, string] {
	return func(yield func(*ts.Node, string) bool) {
		cursor := n.Walk()
		defer cursor.Close()
		for more := cursor.GotoFirstChild(); more; more = cursor.GotoNextSibling() {
			if !yield(cursor.Node(), cursor.FieldName()) {
				return
			}
		}
	}
}
