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
const maxReparses = 1000

// parseFunc parses one source, optionally reusing an edited previous tree.
type parseFunc func(src []byte, old *ts.Tree) (*ts.Tree, error)

// reparsing holds the invariant inputs of one patched-reparse attempt.
type reparsing struct {
	g         *grammar
	first     *ts.Tree
	parse     parseFunc
	maxRounds int
}

// reparsePatched parses patched copies of src while the parse has an
// error, starting from first. It tries closing one-line bodies first so
// comments stay intact when only a one-line body failed; if errors remain it
// blanks balanced block comments and retries. It returns the first tree
// without an error and the source it parsed, (nil, nil, err) when parsing
// stopped with an error, or (nil, nil, nil) when no patch gets there;
// first stays the caller's.
func reparsePatched(g *grammar, first *ts.Tree, src []byte, parse parseFunc) (*ts.Tree, []byte, error) {
	return reparsing{g: g, first: first, parse: parse, maxRounds: maxReparses}.run(src)
}

func (r reparsing) run(src []byte) (*ts.Tree, []byte, error) {
	tree, patched, err := r.closeBodies(r.first, src)
	if err != nil || tree != nil {
		return tree, patched, err
	}
	blanked, ok := blankBlockComments(src)
	if !ok {
		return nil, nil, nil
	}
	tree, err = r.parse(blanked, nil)
	if err != nil {
		return nil, nil, err
	}
	if !tree.RootNode().HasError() {
		return tree, blanked, nil
	}
	return r.closeBodies(tree, blanked)
}

// closeBodies patches spaced closing braces up to r.maxRounds times starting
// from start, closing every intermediate tree (including start when
// start != r.first). It clones src once on the first patch of r.first,
// mutates that buffer in place afterwards, and edits intermediate trees for
// incremental reparsing while leaving r.first untouched.
func (r reparsing) closeBodies(start *ts.Tree, src []byte) (*ts.Tree, []byte, error) {
	tree := start
	buf := src
	var edits []ts.InputEdit
	for range r.maxRounds {
		edits = braceEdits(r.g, tree.RootNode(), buf, edits[:0])
		if len(edits) == 0 {
			break
		}
		var old *ts.Tree
		if tree == r.first {
			buf = slices.Clone(buf)
		} else {
			old = tree
		}
		applyBraceEdits(buf, old, edits)
		next, err := r.parse(buf, old)
		release(tree, r.first)
		if err != nil {
			return nil, nil, err
		}
		tree = next
		if !tree.RootNode().HasError() {
			return tree, buf, nil
		}
	}
	release(tree, r.first)
	return nil, nil, nil
}

// applyBraceEdits writes `;` into buf at every edit offset and, when old is
// non-nil, informs old of each one-byte replacement.
func applyBraceEdits(buf []byte, old *ts.Tree, edits []ts.InputEdit) {
	for i := range edits {
		buf[edits[i].StartByte] = ';'
		if old != nil {
			old.Edit(&edits[i])
		}
	}
}

// release closes a tree of a patched parse, never the first one.
func release(tree, first *ts.Tree) {
	if tree != first {
		tree.Close()
	}
}

// braceEdits appends one-byte replacement edits (`' '` -> `';'`) for the
// spaces right before the closing braces of the class bodies and error nodes
// under n that hold an error. A brace of a string template sits inside its
// string, never right under such a node, so it is never patched.
func braceEdits(g *grammar, n *ts.Node, src []byte, out []ts.InputEdit) []ts.InputEdit {
	holder := n.IsError() || isClassBody(g, n)
	for child := range treesitter.Children(n) {
		switch {
		case holder && isSpacedBrace(g, child, src):
			at := child.StartByte() - 1
			end := child.StartPosition()
			start := ts.Point{Row: end.Row, Column: end.Column - 1}
			out = append(out, ts.InputEdit{
				StartByte:      at,
				OldEndByte:     at + 1,
				NewEndByte:     at + 1,
				StartPosition:  start,
				OldEndPosition: end,
				NewEndPosition: end,
			})
		case child.HasError():
			out = braceEdits(g, child, src, out)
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
