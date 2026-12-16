package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// frame is what the walk keeps of one ancestor of the node it visits, so a
// rule reads what encloses a node without climbing the tree.
type frame struct {
	node ts.Node
	kind kind
	// loops is how a loop written directly inside node nests.
	loops nesting
	// chain links node to its ancestors in the statement, innermost first:
	// the nodes a name mentioned inside node is looked up in.
	chain *scopeLink
	// scope is the link of the nearest node at or above node that opens a
	// scope, nil at the top level.
	scope *scopeLink
}

// newFrame returns the frame n, of kind k, leaves for its descendants, and
// links n in scopes; parent is the frame of its parent, nil at the root of
// the walk.
func newFrame(n *ts.Node, k kind, parent *frame, scopes *localScopes) frame {
	f := frame{node: *n, kind: k}
	if parent != nil {
		f.loops, f.chain, f.scope = parent.loops, parent.chain, parent.scope
	}
	f.loops = loopsInside(k, f.loops)
	f.chain = scopes.link(n.Id(), f.chain)
	if isScope(k) {
		f.scope = f.chain
	}
	return f
}

// place is where the walk stands, shared by the rules: the frames of the
// ancestors of the visited node and the frame of the node itself.
type place struct {
	scopes *localScopes
	up     treesitter.Path[frame]
	here   frame
}

// enter moves the place onto n, of kind k, whose ancestors left up.
func (p *place) enter(n *ts.Node, k kind, up treesitter.Path[frame]) {
	p.up, p.here = up, newFrame(n, k, up.Up(1), p.scopes)
}

// parent returns the frame of the parent of the visited node. Above the
// root of the walk, the top level, it is an empty frame.
func (p *place) parent() frame {
	if f := p.up.Up(1); f != nil {
		return *f
	}
	return frame{}
}

// grandparent returns the frame of the grandparent of the visited node,
// false above the root of the walk.
func (p *place) grandparent() (frame, bool) {
	if f := p.up.Up(2); f != nil {
		return *f, true
	}
	return frame{}, false
}
