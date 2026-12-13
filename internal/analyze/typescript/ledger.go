package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ledger records what the rules find in one file: the occurrences and the
// names left to Resolve of the segment that is open, and the sightings and
// doubts of the whole file. Collect and Resolve each keep one.
type ledger struct {
	path      string
	seg       *segment
	sightings []analyze.Sighting
	doubts    []analyze.Doubt
}

// open makes seg the segment that receives the next occurrences.
func (l *ledger) open(seg *segment) {
	l.seg = seg
}

// count records one occurrence of item at n and a sighting of construct.
func (l *ledger) count(item config.ItemID, construct config.ConstructID, n *ts.Node) {
	l.occur(item, treesitter.SpanOf(n))
	l.sight(construct, treesitter.SpanOf(n))
}

// occur records one occurrence of item in the open segment.
func (l *ledger) occur(item config.ItemID, at treesitter.Span) {
	l.seg.occurrences = append(l.seg.occurrences, occurrenceAt(item, l.path, at))
}

// keyed records one keyed occurrence; the pipeline counts distinct keys.
func (l *ledger) keyed(item config.ItemID, key string, at treesitter.Span) {
	o := occurrenceAt(item, l.path, at)
	o.Key = key
	l.seg.occurrences = append(l.seg.occurrences, o)
}

// sight records that construct appears in the file.
func (l *ledger) sight(construct config.ConstructID, at treesitter.Span) {
	l.sightings = append(l.sightings, sightingAt(construct, l.path, at))
}

// doubt records a construct the analyzer cannot classify for certain.
func (l *ledger) doubt(construct config.ConstructID, question string, at treesitter.Span) {
	l.doubts = append(l.doubts, doubtAt(construct, question, l.path, at))
}

// judge applies a verdict to an argument at the given span.
func (l *ledger) judge(at treesitter.Span, v verdict) {
	switch v {
	case verdictCount:
		l.occur(config.ItemFunctionArgument, at)
		l.sight(config.ConstructFunctionArgument, at)
	case verdictDoubt:
		l.doubt(config.ConstructFunctionArgument, functionArgumentQuestion, at)
	}
}

// keepRef leaves a mention of a module-level name to Resolve.
func (l *ledger) keepRef(ref nameRef) {
	l.seg.refs = append(l.seg.refs, ref)
}

// keepArgument leaves a module-level name passed as an argument to Resolve.
func (l *ledger) keepArgument(a argRef) {
	l.seg.args = append(l.seg.args, a)
}

// keepParent leaves a module-level name a class extends to Resolve.
func (l *ledger) keepParent(ref nameRef) {
	l.seg.parents = append(l.seg.parents, ref)
}

// occurrenceAt is one counted construct of item at the given span.
func occurrenceAt(item config.ItemID, path string, at treesitter.Span) analyze.Occurrence {
	return analyze.Occurrence{
		Item: item, Path: path, Count: 1,
		Line: at.Line, Col: at.Col, EndLine: at.EndLine, EndCol: at.EndCol,
	}
}

// sightingAt is one sighting of construct at the given span.
func sightingAt(construct config.ConstructID, path string, at treesitter.Span) analyze.Sighting {
	return analyze.Sighting{Construct: construct, Path: path, Line: at.Line, Col: at.Col}
}

// doubtAt is one doubt about construct at the given span.
func doubtAt(construct config.ConstructID, question, path string, at treesitter.Span) analyze.Doubt {
	return analyze.Doubt{Construct: construct, Question: question, Path: path, Line: at.Line, Col: at.Col}
}

// keyword returns the first child of n, the keyword a statement starts
// with, which is where a branch, loop or handler occurrence points.
func keyword(n *ts.Node) *ts.Node {
	if first := n.Child(0); first != nil {
		return first
	}
	return n
}
