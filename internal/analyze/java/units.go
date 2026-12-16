package java

import (
	"context"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// The Kind values a Java type unit carries. This grammar has one node kind
// per declaration keyword, so the kind is read from the node.
const (
	unitClass      = jvm.KindClass
	unitInterface  = "interface"
	unitEnum       = "enum"
	unitRecord     = "record"
	unitAnnotation = "annotation"
)

// reader splits a file into its package, its imports and one segment per
// top-level declaration: a type with everything it nests, or a piece of the
// code outside types of a compact source file.
type reader struct {
	ctx          context.Context
	g            *grammar
	in           analyze.CollectInput
	cursor       *ts.TreeCursor
	file         *jvm.File
	declarations []analyze.Declaration
}

// newReader returns a reader of the file in, which stops measuring once
// ctx ends.
func newReader(ctx context.Context, g *grammar, in analyze.CollectInput, cursor *ts.TreeCursor) *reader {
	return &reader{ctx: ctx, g: g, in: in, cursor: cursor, file: &jvm.File{}}
}

// read visits every top-level node in source order.
func (r *reader) read(root *ts.Node) {
	for _, child := range treesitter.NamedChildren(root) {
		n := child
		r.top(&n)
	}
}

// top routes one top-level node.
func (r *reader) top(n *ts.Node) {
	k := r.g.kindOf(n)
	if unit, ok := unitKind(k); ok {
		r.typeSegment(n, unit)
		return
	}
	switch {
	case k == kindPackageDeclaration:
		r.file.Package = treesitter.Text(treesitter.FirstNamedChild(n), r.in.Src)
	case k == kindImportDeclaration:
		r.file.Imports = append(r.file.Imports, readImport(r.g, n, r.in.Src))
	case k == kindModuleDeclaration, r.g.isComment(n):
	default:
		r.outsideSegment(n)
	}
}

// typeSegment declares a top-level type with its member types and, on a
// full pass, measures it.
func (r *reader) typeSegment(n *ts.Node, unit string) {
	name := treesitter.Text(n.ChildByFieldId(r.g.fields.name), r.in.Src)
	types := declareType(declarer{g: r.g, src: r.in.Src, pkg: r.file.Package}, n, name, unit)
	r.declarations = append(r.declarations, types...)
	if !r.in.Full {
		return
	}
	seg := jvm.NewSegment(treesitter.SpanOf(declarationStart(r.g, n)))
	seg.Type, seg.Name, seg.Kind = true, name, unit
	r.collect(seg, n)
}

// outsideSegment measures code outside types: a top-level method, field or
// statement of a compact source file.
func (r *reader) outsideSegment(n *ts.Node) {
	if r.in.Full {
		r.collect(jvm.NewSegment(treesitter.SpanOf(n)), n)
	}
}

// collect walks the subtree of n into seg and keeps seg.
func (r *reader) collect(seg *jvm.Segment, n *ts.Node) {
	c := newCollector(r.g, r.in, r.file, seg)
	treesitter.Walk(r.ctx, r.cursor, n, c.visit)
	r.file.Segments = append(r.file.Segments, seg)
}

// unitKind returns the reported kind of a type declaration node, false when
// the node is not a type declaration.
func unitKind(k kind) (string, bool) {
	switch k {
	case kindClassDeclaration:
		return unitClass, true
	case kindInterfaceDeclaration:
		return unitInterface, true
	case kindEnumDeclaration:
		return unitEnum, true
	case kindRecordDeclaration:
		return unitRecord, true
	case kindAnnotationTypeDeclaration:
		return unitAnnotation, true
	default:
		return "", false
	}
}

// declarationStart returns the first child of n that is not its modifiers,
// which is the keyword the declaration is reported at. Annotations live
// inside the modifiers node, so `@Deprecated class H` is reported at
// `class` too.
func declarationStart(g *grammar, n *ts.Node) *ts.Node {
	for i := uint(0); i < n.ChildCount(); i++ {
		child := n.Child(i)
		if child == nil || g.kindOf(child) == kindModifiers {
			continue
		}
		return child
	}
	return n
}
