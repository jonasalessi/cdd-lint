package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// readImport reads one import: the qualified path, the alias after `as`
// (a bare identifier beside the path) or else the last segment, and the
// star of an on-demand import.
func readImport(g *grammar, n *ts.Node, src []byte) jvm.Import {
	path := g.childOfKind(n, kindQualifiedIdentifier)
	imp := jvm.Import{
		Path:     treesitter.Text(path, src),
		OnDemand: hasToken(n, g.tokens.star),
		At:       treesitter.SpanOf(n),
	}
	if !imp.OnDemand {
		imp.Binding = treesitter.Text(binding(g, n, path), src)
	}
	return imp
}

// binding returns the node of the local name an import introduces.
func binding(g *grammar, n, path *ts.Node) *ts.Node {
	if alias := g.childOfKind(n, kindIdentifier); alias != nil {
		return alias
	}
	if path == nil || path.NamedChildCount() == 0 {
		return nil
	}
	return path.NamedChild(path.NamedChildCount() - 1)
}
