package typescript

import ts "github.com/tree-sitter/go-tree-sitter"

// pendingRef is a name recorded during the walk and settled after it, once
// every local declaration of the statement is known: a name declared after
// its mention still hides the module-level one.
type pendingRef struct {
	ref nameRef
	// typeSpace marks a mention in a type position.
	typeSpace bool
	// callback marks an argument of a known higher-order call.
	callback bool
	// chain holds the ids of the nodes that enclose the mention, innermost
	// first.
	chain []uintptr
}

// pendingAt is ref, mentioned at n, with the chain of nodes that enclose n.
func pendingAt(ref nameRef, n *ts.Node) pendingRef {
	p := pendingRef{ref: ref}
	for a := n.Parent(); a != nil; a = a.Parent() {
		p.chain = append(p.chain, a.Id())
	}
	return p
}
