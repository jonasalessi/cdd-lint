package kotlin

import (
	"context"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// The Kind values a Kotlin type unit carries. The grammar folds interfaces,
// enums, sealed, data and annotation classes into class_declaration; the
// keyword is read once per unit so the report never calls an interface a
// class.
const (
	unitClass     = jvm.KindClass
	unitInterface = "interface"
	unitEnum      = "enum"
	unitObject    = "object"
	unitTypeAlias = "typealias"
)

// reader splits a file into its package, its imports and one segment per
// top-level declaration: a type with everything it nests, or one function
// or property of the code outside types.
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
	if unit, name := typeOf(r.g, n); unit != "" {
		r.typeSegment(n, unit, treesitter.Text(name, r.in.Src))
		return
	}
	switch {
	case k == kindPackageHeader:
		r.file.Package = treesitter.Text(r.g.childOfKind(n, kindQualifiedIdentifier), r.in.Src)
	case k == kindImport:
		r.file.Imports = append(r.file.Imports, readImport(r.g, n, r.in.Src))
	case k == kindFileAnnotation, r.g.isComment(n):
	default:
		r.outsideSegment(n, k)
	}
}

// typeSegment declares a top-level type with its member types and, on a
// full pass, measures it.
func (r *reader) typeSegment(n *ts.Node, unit, name string) {
	types := declareType(declarer{g: r.g, src: r.in.Src, pkg: r.file.Package}, n, name, unit)
	r.declarations = append(r.declarations, types...)
	if !r.in.Full {
		return
	}
	seg := jvm.NewSegment(treesitter.SpanOf(declarationStart(r.g, n)))
	seg.Type, seg.Name, seg.Kind = true, name, unit
	r.collect(seg, n)
}

// outsideSegment declares a top-level function or property and, on a full
// pass, measures it as code outside types.
func (r *reader) outsideSegment(n *ts.Node, k kind) {
	switch k {
	case kindFunctionDeclaration:
		r.declare(treesitter.Text(n.ChildByFieldId(r.g.fields.name), r.in.Src), analyze.DeclFunction)
	case kindPropertyDeclaration:
		r.declare(treesitter.Text(propertyName(r.g, n), r.in.Src), analyze.DeclConstant)
	}
	if r.in.Full {
		r.collect(jvm.NewSegment(treesitter.SpanOf(declarationStart(r.g, n))), n)
	}
}

// declare adds a top-level declaration of the file's package.
func (r *reader) declare(name string, k analyze.DeclKind) {
	if name != "" {
		r.declarations = append(r.declarations, analyze.Declaration{Scope: r.file.Package, Name: name, Kind: k})
	}
}

// collect walks the subtree of n into seg and keeps seg.
func (r *reader) collect(seg *jvm.Segment, n *ts.Node) {
	c := newCollector(r.g, r.in, r.file, seg)
	treesitter.Walk(r.ctx, r.cursor, n, c.visit)
	r.file.Segments = append(r.file.Segments, seg)
}

// typeOf returns the unit kind and the name node of a type declaration, an
// empty kind when n declares no type. A type alias names a type too.
func typeOf(g *grammar, n *ts.Node) (string, *ts.Node) {
	switch g.kindOf(n) {
	case kindClassDeclaration:
		return classKind(g, n), n.ChildByFieldId(g.fields.name)
	case kindObjectDeclaration:
		return unitObject, n.ChildByFieldId(g.fields.name)
	case kindTypeAlias:
		return unitTypeAlias, n.ChildByFieldId(g.fields.kindType)
	default:
		return "", nil
	}
}

// classKind reads the keyword of a class_declaration: `interface` for
// interfaces, `enum` for a class carrying the enum modifier, `class` for
// everything else.
func classKind(g *grammar, n *ts.Node) string {
	if isInterface(g, n) {
		return unitInterface
	}
	if hasEnumModifier(g, n) {
		return unitEnum
	}
	return unitClass
}

// isInterface reports whether a class_declaration declares an interface.
func isInterface(g *grammar, n *ts.Node) bool {
	return g.kindOf(n) == kindClassDeclaration && hasToken(n, g.tokens.interfaceKeyword)
}

// hasEnumModifier reports whether the declaration's modifiers hold the enum
// class modifier.
func hasEnumModifier(g *grammar, n *ts.Node) bool {
	mods := g.childOfKind(n, kindModifiers)
	if mods == nil {
		return false
	}
	for _, child := range treesitter.NamedChildren(mods) {
		m := child
		if g.kindOf(&m) == kindClassModifier && hasToken(&m, g.tokens.enum) {
			return true
		}
	}
	return false
}

// declarationStart returns the first child of n that is not its modifiers,
// which is the keyword the declaration is reported at.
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

// propertyName returns the identifier of a property's variable
// declaration.
func propertyName(g *grammar, n *ts.Node) *ts.Node {
	if v := g.childOfKind(n, kindVariableDeclaration); v != nil {
		return treesitter.FirstNamedChild(v)
	}
	return nil
}
