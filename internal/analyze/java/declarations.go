package java

import (
	"slices"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// declarer builds the table entries of the types one file declares.
type declarer struct {
	g   *grammar
	src []byte
	pkg string
	out []analyze.Declaration
}

// declareType returns the entries of the top-level type n, named name and
// of kind unit, and of every member type nested in it. Local and anonymous
// types have no name outside their code, so they have no entry.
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
		unit, _ := unitKind(d.g.kindOf(&m))
		inner := append(slices.Clip(path), treesitter.Text(m.ChildByFieldId(d.g.fields.name), d.src))
		d.out = append(d.out, jvm.NestedDecl(d.pkg, inner, unit))
		d.nested(&m, inner)
	}
}

// memberTypes returns the type declarations among the members of the type
// n. An enum keeps its members after the constants.
func memberTypes(g *grammar, n *ts.Node) []ts.Node {
	body := n.ChildByFieldId(g.fields.body)
	if body == nil {
		return nil
	}
	members := treesitter.NamedChildren(body)
	if rest := g.childOfKind(body, kindEnumBodyDeclarations); rest != nil {
		members = append(members, treesitter.NamedChildren(rest)...)
	}
	return slices.DeleteFunc(members, func(m ts.Node) bool {
		_, isType := unitKind(g.kindOf(&m))
		return !isType
	})
}
