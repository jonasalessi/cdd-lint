package typescript

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// The pinned tree-sitter-typescript grammar inserts an automatic semicolon
// after `export` at a line break, parsing `export` as a bare identifier
// expression statement instead of starting an export statement. Bridging the
// whitespace/comment gap after a bare `export` with ASCII spaces of equal
// byte length lets the grammar parse the export statement, and applying
// tree.Edit in reverse byte order restores exact original line, column and
// byte positions.

// maxReparses bounds how many patched reparse rounds one file gets.
const maxReparses = 4

// keywordExport is the reserved keyword that can never stand alone as an
// expression statement in TypeScript or JavaScript.
const keywordExport = "export"

// parseFunc parses one source buffer with the file's grammar.
type parseFunc func(src []byte) (*ts.Tree, error)

// grammarParseFunc parses one source buffer with a grammar under ctx.
type grammarParseFunc func(ctx context.Context, g *grammar, src []byte) (*ts.Tree, error)

// byteSpan is one half-open byte range [start, end) in src that was bridged
// with spaces.
type byteSpan struct {
	start uint
	end   uint
}

// positionedGap pairs a bridged byte span with its original start and end
// positions in src.
type positionedGap struct {
	startByte uint
	endByte   uint
	origStart ts.Point
	origEnd   ts.Point
}

// parseFile parses src with g within one shared parse budget and, when the
// tree contains a bare `export` expression statement split by a line break,
// reparses a space-bridged copy with restored positions.
func parseFile(ctx context.Context, g *grammar, src []byte, run grammarParseFunc) (*ts.Tree, error) {
	fileBudget := treesitter.Budget(ctx)
	fileCtx, cancel := context.WithTimeout(ctx, fileBudget)
	defer cancel()
	tree, err := run(fileCtx, g, src)
	if err != nil {
		return nil, fileParseError(ctx, fileBudget, err)
	}
	parse := func(patched []byte) (*ts.Tree, error) { return run(fileCtx, g, patched) }
	retried, err := reparseExportNewlines(g, tree, src, parse)
	if err != nil {
		tree.Close()
		return nil, fileParseError(ctx, fileBudget, err)
	}
	if retried != nil {
		tree.Close()
		return retried, nil
	}
	return tree, nil
}

// fileParseError translates an error from the per-file timeout context so a
// file that exhausts its own ParseBudget stays a file error rather than
// signaling a run-wide DeadlineExceeded.
func fileParseError(ctx context.Context, fileBudget time.Duration, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if fileBudget < treesitter.ParseBudget {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("parsing did not finish within %s", treesitter.ParseBudget)
	}
	return err
}

// reparseExportNewlines checks whether first contains any bare `export`
// expression statements separated from the following token by a line break,
// and if so reparses a space-bridged copy of src and restores exact original
// positions on the returned tree. It returns (nil, nil) when no patch applies
// or the patched parse still has an error, leaving first open for the caller.
func reparseExportNewlines(g *grammar, first *ts.Tree, src []byte, parse parseFunc) (*ts.Tree, error) {
	return exportReparser{g: g, first: first, parse: parse, maxRounds: maxReparses}.run(src)
}

// exportReparser holds the invariant inputs of one patched-reparse attempt.
type exportReparser struct {
	g         *grammar
	first     *ts.Tree
	parse     parseFunc
	maxRounds int
}

func (r exportReparser) run(src []byte) (*ts.Tree, error) {
	finder := exportSpanFinder{g: r.g}
	tree := r.first
	buf := src
	var all []byteSpan
	for range r.maxRounds {
		found := finder.find(tree.RootNode(), buf, nil)
		if len(found) == 0 {
			break
		}
		if tree == r.first {
			buf = slices.Clone(buf)
		}
		bridgeSpans(buf, found)
		all = append(all, found...)
		next, err := r.parse(buf)
		r.release(tree)
		if err != nil {
			return nil, err
		}
		tree = next
	}
	if tree == r.first {
		return nil, nil
	}
	if tree.RootNode().HasError() {
		tree.Close()
		return nil, nil
	}
	positionRestorer{src: src, spans: all}.apply(tree)
	return tree, nil
}

func (r exportReparser) release(tree *ts.Tree) {
	if tree != r.first {
		tree.Close()
	}
}

// exportSpanFinder walks top-level and module/namespace statement lists to
// locate whitespace/comment gaps after bare `export` expression statements.
type exportSpanFinder struct {
	g *grammar
}

func (f exportSpanFinder) find(n *ts.Node, src []byte, out []byteSpan) []byteSpan {
	var pendingEnd uint
	for child := range treesitter.Children(n) {
		if child.IsExtra() && !child.IsError() {
			continue
		}
		if pendingEnd > 0 {
			out = appendGapIfValid(out, src, pendingEnd, child.StartByte())
			pendingEnd = 0
		}
		if end, ok := f.bareExportEnd(child, src); ok {
			pendingEnd = end
			continue
		}
		out = f.descendContainer(child, src, out)
	}
	return out
}

// descendContainer enters ambient declarations, module/namespace blocks and
// top-level error nodes where export statements can live.
func (f exportSpanFinder) descendContainer(n *ts.Node, src []byte, out []byteSpan) []byteSpan {
	if n.IsError() {
		return f.find(n, src, out)
	}
	switch f.g.kindOf(n) {
	case kindAmbientDeclaration, kindModule, kindInternalModule:
		for child := range treesitter.Children(n) {
			if !child.IsExtra() || child.IsError() {
				out = f.descendModuleChild(child, src, out)
			}
		}
	}
	return out
}

func (f exportSpanFinder) descendModuleChild(n *ts.Node, src []byte, out []byteSpan) []byteSpan {
	switch f.g.kindOf(n) {
	case kindStatementBlock:
		return f.find(n, src, out)
	case kindModule, kindInternalModule:
		return f.descendContainer(n, src, out)
	}
	return out
}

// bareExportEnd reports the end byte of the `export` identifier when n is an
// expression_statement whose sole non-extra, non-missing syntax child is
// `export`.
func (f exportSpanFinder) bareExportEnd(n *ts.Node, src []byte) (uint, bool) {
	if f.g.kindOf(n) != kindExpressionStatement {
		return 0, false
	}
	var ident *ts.Node
	for child := range treesitter.Children(n) {
		if child.IsExtra() || child.IsMissing() {
			continue
		}
		if ident != nil || f.g.kindOf(child) != kindIdentifier {
			return 0, false
		}
		ident = child
	}
	if ident == nil {
		return 0, false
	}
	start, end := ident.StartByte(), ident.EndByte()
	if end-start != uint(len(keywordExport)) || string(src[start:end]) != keywordExport {
		return 0, false
	}
	return end, true
}

func appendGapIfValid(out []byteSpan, src []byte, start, end uint) []byteSpan {
	if end > start && int(end) <= len(src) && (&gapScanner{gap: src[start:end]}).valid() {
		return append(out, byteSpan{start: start, end: end})
	}
	return out
}

func bridgeSpans(buf []byte, spans []byteSpan) {
	for _, sp := range spans {
		for i := sp.start; i < sp.end; i++ {
			buf[i] = ' '
		}
	}
}

// gapScanner verifies that a byte slice holds at least one line terminator
// and only ASCII whitespace and JS/TS comments (never `;`).
type gapScanner struct {
	gap        []byte
	i          int
	hasNewline bool
}

func (s *gapScanner) valid() bool {
	for s.i < len(s.gap) {
		if !s.step() {
			return false
		}
	}
	return s.hasNewline
}

func (s *gapScanner) step() bool {
	switch b := s.gap[s.i]; {
	case b == '\n' || b == '\r':
		s.hasNewline = true
		s.i++
		return true
	case b == ' ' || b == '\t' || b == '\v' || b == '\f':
		s.i++
		return true
	case b == '/' && s.i+1 < len(s.gap) && s.gap[s.i+1] == '/':
		s.skipLineComment()
		return true
	case b == '/' && s.i+1 < len(s.gap) && s.gap[s.i+1] == '*':
		return s.skipBlockComment()
	default:
		return false
	}
}

func (s *gapScanner) skipLineComment() {
	s.i += 2
	for s.i < len(s.gap) && s.gap[s.i] != '\n' && s.gap[s.i] != '\r' {
		s.i++
	}
}

func (s *gapScanner) skipBlockComment() bool {
	s.i += 2
	for s.i+1 < len(s.gap) {
		if s.gap[s.i] == '*' && s.gap[s.i+1] == '/' {
			s.i += 2
			return true
		}
		if s.gap[s.i] == '\n' || s.gap[s.i] == '\r' {
			s.hasNewline = true
		}
		s.i++
	}
	return false
}

// positionRestorer edits a reparsed tree in reverse byte order so every node
// regains its exact line and column in src while keeping its byte offsets.
type positionRestorer struct {
	src   []byte
	spans []byteSpan
}

func (p positionRestorer) apply(tree *ts.Tree) {
	slices.SortFunc(p.spans, func(a, b byteSpan) int { return cmp.Compare(a.start, b.start) })
	edits := p.buildEdits(p.locateGaps())
	for i := len(edits) - 1; i >= 0; i-- {
		tree.Edit(&edits[i])
	}
}

func (p positionRestorer) locateGaps() []positionedGap {
	gaps := make([]positionedGap, len(p.spans))
	var cur pointCursor
	for i, sp := range p.spans {
		origStart := cur.advanceTo(p.src, sp.start)
		origEnd := cur.advanceTo(p.src, sp.end)
		gaps[i] = positionedGap{
			startByte: sp.start,
			endByte:   sp.end,
			origStart: origStart,
			origEnd:   origEnd,
		}
	}
	return gaps
}

func (p positionRestorer) buildEdits(gaps []positionedGap) []ts.InputEdit {
	edits := make([]ts.InputEdit, len(gaps))
	var prevPatchedEnd, prevOrigEnd ts.Point
	for i, g := range gaps {
		pStart := g.origStart
		if i > 0 {
			pStart = advancePoint(prevPatchedEnd, prevOrigEnd, g.origStart)
		}
		pEnd := ts.Point{Row: pStart.Row, Column: pStart.Column + (g.endByte - g.startByte)}
		edits[i] = ts.InputEdit{
			StartByte:      g.startByte,
			OldEndByte:     g.endByte,
			NewEndByte:     g.endByte,
			StartPosition:  pStart,
			OldEndPosition: pEnd,
			NewEndPosition: advancePoint(pStart, g.origStart, g.origEnd),
		}
		prevPatchedEnd = pEnd
		prevOrigEnd = g.origEnd
	}
	return edits
}

// pointCursor tracks a byte offset and its tree-sitter row/column in src.
type pointCursor struct {
	off uint
	pos ts.Point
}

func (c *pointCursor) advanceTo(src []byte, target uint) ts.Point {
	for c.off < target {
		if src[c.off] == '\n' {
			c.pos.Row++
			c.pos.Column = 0
		} else {
			c.pos.Column++
		}
		c.off++
	}
	return c.pos
}

// advancePoint applies the relative row/column span from..to onto base.
func advancePoint(base, from, to ts.Point) ts.Point {
	if to.Row == from.Row {
		return ts.Point{Row: base.Row, Column: base.Column + (to.Column - from.Column)}
	}
	return ts.Point{Row: base.Row + (to.Row - from.Row), Column: to.Column}
}
