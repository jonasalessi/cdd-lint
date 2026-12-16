package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"
)

// nameParts holds the type identifiers ahead of the walk that name no type
// of their own: the segments of a qualified type name and the name a type
// parameter declares. The rule of their parent pushes them, and the walk
// meets them in the order they leave the stack, because it reads a whole
// subtree before the next sibling.
type nameParts struct {
	ids []uintptr
}

// push adds the type identifiers among children, the named children of one
// node in order.
func (p *nameParts) push(g *grammar, children []ts.Node) {
	for i := len(children) - 1; i >= 0; i-- {
		if g.kindOf(&children[i]) == kindTypeIdentifier {
			p.ids = append(p.ids, children[i].Id())
		}
	}
}

// take reports whether n is the next part the walk meets, and drops it.
func (p *nameParts) take(n *ts.Node) bool {
	last := len(p.ids) - 1
	if last < 0 || p.ids[last] != n.Id() {
		return false
	}
	p.ids = p.ids[:last]
	return true
}
