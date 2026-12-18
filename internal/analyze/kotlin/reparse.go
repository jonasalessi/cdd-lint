package kotlin

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// The pinned grammar rejects a class body that holds a member and closes on
// the same line, `class R { val x = 1 }`, yet accepts `class R { val x = 1;}`.
// Putting a semicolon in place of the space before the brace keeps every
// byte offset, so the positions of the patched source are those of the
// file.

// maxReparses bounds how many patched parses one file gets. Each round
// patches the bodies the previous parse rejected, since a body that fails
// can hide the ones after it.
const maxReparses = 4

// parseFunc parses one source.
type parseFunc func(src []byte) (*ts.Tree, error)

// reparsePatched parses patched copies of src while the parse has an
// error, starting from first. It returns the first tree without an error
// and the source it parsed, or nil when no patch gets there; first stays
// the caller's.
func reparsePatched(g *grammar, first *ts.Tree, src []byte, parse parseFunc) (*ts.Tree, []byte) {
	tree := first
	for range maxReparses {
		patched, ok := closeBodies(g, tree.RootNode(), src)
		if !ok {
			break
		}
		next, err := parse(patched)
		release(tree, first)
		if err != nil {
			return nil, nil
		}
		tree, src = next, patched
		if !tree.RootNode().HasError() {
			return tree, src
		}
	}
	release(tree, first)
	return nil, nil
}

// release closes a tree of a patched parse, never the first one.
func release(tree, first *ts.Tree) {
	if tree != first {
		tree.Close()
	}
}

// closeBodies returns a copy of src with a semicolon before each closing
// brace that needs one, false when none does.
func closeBodies(g *grammar, root *ts.Node, src []byte) ([]byte, bool) {
	spaces := spacesBeforeBraces(g, root, src, nil)
	if len(spaces) == 0 {
		return nil, false
	}
	patched := slices.Clone(src)
	for _, at := range spaces {
		patched[at] = ';'
	}
	return patched, true
}

// spacesBeforeBraces appends the offsets of the spaces right before the
// closing braces of the class bodies and error nodes under n that hold an
// error. A brace of a string template sits inside its string, never right
// under such a node, so it is never patched.
func spacesBeforeBraces(g *grammar, n *ts.Node, src []byte, out []uint) []uint {
	holder := n.IsError() || isClassBody(g, n)
	for child := range treesitter.Children(n) {
		switch {
		case holder && isSpacedBrace(g, child, src):
			out = append(out, child.StartByte()-1)
		case child.HasError():
			out = spacesBeforeBraces(g, child, src, out)
		}
	}
	return out
}

// isClassBody reports whether n is the body of a class, object or enum.
func isClassBody(g *grammar, n *ts.Node) bool {
	k := g.kindOf(n)
	return k == kindClassBody || k == kindEnumClassBody
}

// isSpacedBrace reports whether n is a closing brace written right after a
// space.
func isSpacedBrace(g *grammar, n *ts.Node, src []byte) bool {
	at := n.StartByte()
	return !n.IsNamed() && !n.IsMissing() && n.KindId() == g.tokens.rBrace && at > 0 && src[at-1] == ' '
}
