package jvm

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Recorder writes what the rules of a JVM language read into one segment:
// its counted occurrences and its names, and the file's sightings and
// doubts.
type Recorder struct {
	Src  []byte
	Path string
	File *File
	Seg  *Segment
}

// Count adds one occurrence of item at n and a sighting of construct.
func (r *Recorder) Count(item config.ItemID, construct config.ConstructID, n *ts.Node) {
	r.Add(item, n)
	r.Sight(construct, n)
}

// Add adds one occurrence of item at n.
func (r *Recorder) Add(item config.ItemID, n *ts.Node) {
	at := treesitter.SpanOf(n)
	r.Seg.Occurrences = append(r.Seg.Occurrences, analyze.Occurrence{
		Item: item, Path: r.Path, Count: 1,
		Line: at.Line, Col: at.Col, EndLine: at.EndLine, EndCol: at.EndCol,
	})
}

// Sight records that construct appears at n.
func (r *Recorder) Sight(construct config.ConstructID, n *ts.Node) {
	line, col := treesitter.Position(n)
	r.File.Sightings = append(r.File.Sightings, analyze.Sighting{
		Construct: construct, Path: r.Path, Line: line, Col: col,
	})
}

// Doubt records d at n, in the file's doubts.
func (r *Recorder) Doubt(d analyze.Doubt, n *ts.Node) {
	d.Path = r.Path
	d.Line, d.Col = treesitter.Position(n)
	r.File.Doubts = append(r.File.Doubts, d)
}

// Ref records a name that may reference a type.
func (r *Recorder) Ref(segments []string, form Form, at treesitter.Span) {
	r.Seg.Refs = append(r.Seg.Refs, Ref{Segments: segments, Form: form, At: at})
}

// Text returns the source of n.
func (r *Recorder) Text(n *ts.Node) string {
	return treesitter.Text(n, r.Src)
}
