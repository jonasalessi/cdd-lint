package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// frame is what the walk keeps of one ancestor of the node it visits, so a
// rule reads what encloses a node without climbing the tree.
type frame struct {
	node ts.Node
	kind kind
	// loops is the nesting of a loop written directly inside node.
	loops jvm.Nesting
}

// newFrame returns the frame n, of kind k, leaves for its descendants;
// parent is the frame of its parent, nil at the root of the walk.
func newFrame(n *ts.Node, k kind, parent *frame) frame {
	return frame{node: *n, kind: k, loops: loopsInside(k, loopsOf(parent))}
}

// kindAt returns the kind of the node f stands for, kindOther above the
// root of the walk.
func kindAt(f *frame) kind {
	if f == nil {
		return kindOther
	}
	return f.kind
}

// nodeOf returns the node f stands for, nil above the root of the walk.
func nodeOf(f *frame) *ts.Node {
	if f == nil {
		return nil
	}
	return &f.node
}

// loopsOf returns the nesting of a loop written directly inside the node f
// stands for; above the root of the walk no loop encloses anything.
func loopsOf(f *frame) jvm.Nesting {
	if f == nil {
		return jvm.NotNested
	}
	return f.loops
}

// ancestors is the path from the root of the walk to the visited node.
type ancestors = treesitter.Path[frame]
