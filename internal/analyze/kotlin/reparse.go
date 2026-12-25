package kotlin

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// The pinned grammar rejects two valid Kotlin forms: a class body that holds
// a member and closes on the same line (`class R { val x = 1 }`), and a block
// comment immediately before a declaration or statement on the same line after
// a line break (`/** doc */ val x = 1`). Blanking balanced block comments with
// spaces (preserving `\n` and `\r`) and putting a semicolon in place of the
// space before a closing brace keeps every byte offset, so the positions of
// the patched source are those of the file.

// maxReparses bounds how many close-body patched parses one file gets. Each
// round patches the bodies the previous parse rejected, since a body that
// fails can hide the ones after it.
const maxReparses = 4

// parseFunc parses one source.
type parseFunc func(src []byte) (*ts.Tree, error)

// reparsing holds the invariant inputs of one patched-reparse attempt.
type reparsing struct {
	g     *grammar
	first *ts.Tree
	parse parseFunc
}

// reparsePatched parses patched copies of src while the parse has an
// error, starting from first. It tries closing one-line bodies first so
// comments stay intact when only a one-line body failed; if errors remain it
// blanks balanced block comments and retries. It returns the first tree
// without an error and the source it parsed, or nil when no patch gets there;
// first stays the caller's.
func reparsePatched(g *grammar, first *ts.Tree, src []byte, parse parseFunc) (*ts.Tree, []byte) {
	return reparsing{g: g, first: first, parse: parse}.run(src)
}

func (r reparsing) run(src []byte) (*ts.Tree, []byte) {
	tree, patched, stopped := r.closeBodies(r.first, src)
	if stopped || tree != nil {
		return tree, patched
	}
	blanked, ok := blankBlockComments(src)
	if !ok {
		return nil, nil
	}
	tree, err := r.parse(blanked)
	if err != nil {
		return nil, nil
	}
	if !tree.RootNode().HasError() {
		return tree, blanked
	}
	tree, patched, _ = r.closeBodies(tree, blanked)
	return tree, patched
}

// closeBodies applies closeBodies up to maxReparses times starting from
// start, closing every intermediate tree (including start when
// start != r.first). stopped is true when parse itself returned an error.
func (r reparsing) closeBodies(start *ts.Tree, src []byte) (tree *ts.Tree, patched []byte, stopped bool) {
	tree = start
	for range maxReparses {
		nextSrc, ok := closeBodies(r.g, tree.RootNode(), src)
		if !ok {
			break
		}
		next, err := r.parse(nextSrc)
		release(tree, r.first)
		if err != nil {
			return nil, nil, true
		}
		tree, src = next, nextSrc
		if !tree.RootNode().HasError() {
			return tree, src, false
		}
	}
	release(tree, r.first)
	return nil, nil, false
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
