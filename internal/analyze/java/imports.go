package java

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// readImport reads one import statement. The grammar spells `static` as an
// anonymous token and `.*` as an asterisk beside the path, so a static
// import is the one whose path is not the second child.
func readImport(g *grammar, n *ts.Node, src []byte) jvm.Import {
	name := importName(g, n)
	imp := jvm.Import{
		Path:     treesitter.Text(name, src),
		Static:   isStatic(n),
		OnDemand: g.childOfKind(n, kindAsterisk) != nil,
		At:       treesitter.SpanOf(n),
	}
	if !imp.OnDemand && name != nil {
		imp.Binding = treesitter.Text(nodeOr(name.ChildByFieldId(g.fields.name), name), src)
	}
	return imp
}

// importName returns the child naming what an import brings in: a
// scoped_identifier, or a bare identifier for a single-segment import.
func importName(g *grammar, n *ts.Node) *ts.Node {
	if name := g.childOfKind(n, kindScopedIdentifier); name != nil {
		return name
	}
	return g.childOfKind(n, kindIdentifier)
}

// isStatic reports whether the import carries the `static` keyword: an
// anonymous token between `import` and the path.
func isStatic(n *ts.Node) bool {
	second := n.Child(1)
	return second != nil && !second.IsNamed() && second.Kind() == keywordStatic
}

// keywordStatic is the modifier of a static import.
const keywordStatic = "static"

// nodeOr returns n when the grammar gave one and fallback otherwise.
func nodeOr(n, fallback *ts.Node) *ts.Node {
	if n == nil {
		return fallback
	}
	return n
}
