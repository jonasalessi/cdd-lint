package kotlin

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// companionName is the name of a companion object declared without one.
const companionName = "Companion"

// declarer builds the table entries of the types one file declares.
type declarer struct {
	g   *grammar
	src []byte
	pkg string
	out []analyze.Declaration
}

// declareType returns the entries of the top-level type n, named name and
// of kind unit, and of every class, object and companion nested in it.
// Local and anonymous types have no name outside their code, so they have
// no entry.
func declareType(d declarer, n *ts.Node, name, unit string) []analyze.Declaration {
	d.out = append(d.out, jvm.TypeDecl(d.pkg, name, unit))
	d.nested(n, []string{name})
	return d.out
}

// nested adds an entry for each member type of the type n, whose path from
// the top-level type is path, and for theirs in turn.
func (d *declarer) nested(n *ts.Node, path []string) {
	for _, member := range memberTypes(d.g, n) {
		m := member
		unit, name := memberType(d.g, &m, d.src)
		inner := append(slices.Clip(path), name)
		d.out = append(d.out, jvm.NestedDecl(d.pkg, inner, unit))
		d.nested(&m, inner)
	}
}

// memberTypes returns the type declarations among the members of the type
// n, the companion object included.
func memberTypes(g *grammar, n *ts.Node) []ts.Node {
	body := g.childOfKind(n, kindClassBody)
	if body == nil {
		body = g.childOfKind(n, kindEnumClassBody)
	}
	if body == nil {
		return nil
	}
	return slices.DeleteFunc(treesitter.NamedChildren(body), func(m ts.Node) bool {
		return !isMemberType(g, &m)
	})
}

// isMemberType reports whether a member declares a type.
func isMemberType(g *grammar, n *ts.Node) bool {
	unit, _ := typeOf(g, n)
	return unit != "" || g.kindOf(n) == kindCompanionObject
}

// memberType returns the kind and name of a member type declaration.
func memberType(g *grammar, n *ts.Node, src []byte) (unit, name string) {
	if g.kindOf(n) != kindCompanionObject {
		unit, nameNode := typeOf(g, n)
		return unit, treesitter.Text(nameNode, src)
	}
	if nameNode := n.ChildByFieldId(g.fields.name); nameNode != nil {
		return unitObject, treesitter.Text(nameNode, src)
	}
	return unitObject, companionName
}
