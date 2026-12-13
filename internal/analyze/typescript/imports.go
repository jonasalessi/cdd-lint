package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// importReader records the bindings of the import statements of a file in
// its module scope.
type importReader struct {
	g      *grammar
	src    []byte
	module *moduleScope
}

// read records the bindings of one import statement. A side-effect import
// binds nothing and is not recorded.
func (r *importReader) read(n *ts.Node) {
	spec := specifierOf(r.g, n, r.src)
	if spec == "" {
		return
	}
	for _, child := range treesitter.NamedChildren(n) {
		clause := child
		switch r.g.kindOf(&clause) {
		case kindImportClause:
			r.readImportClause(&clause, spec)
		case kindImportRequireClause:
			r.bindFirstIdentifier(&clause, spec)
		}
	}
}

// specifierOf returns the unquoted module specifier of an import or export
// statement. `import x = require("y")` hangs its string off the clause.
func specifierOf(g *grammar, n *ts.Node, src []byte) string {
	source := n.ChildByFieldId(g.fields.source)
	if source == nil {
		source = requireSource(g, n)
	}
	return unquote(treesitter.Text(source, src))
}

// requireSource returns the source string of the statement's
// import_require_clause, nil when it has none.
func requireSource(g *grammar, n *ts.Node) *ts.Node {
	for _, child := range treesitter.NamedChildren(n) {
		clause := child
		if g.kindOf(&clause) == kindImportRequireClause {
			return clause.ChildByFieldId(g.fields.source)
		}
	}
	return nil
}

// unquote strips the quotes of a string literal.
func unquote(raw string) string {
	if len(raw) < 2 {
		return ""
	}
	return raw[1 : len(raw)-1]
}

// readImportClause records the default name, the namespace name and the
// named imports of one import clause.
func (r *importReader) readImportClause(clause *ts.Node, spec string) {
	for _, child := range treesitter.NamedChildren(clause) {
		n := child
		switch r.g.kindOf(&n) {
		case kindIdentifier:
			r.bind(&n, spec, exportDefault)
		case kindNamespaceImport:
			r.bindFirstIdentifier(&n, spec)
		case kindNamedImports:
			r.readNamedImports(&n, spec)
		}
	}
}

// bindFirstIdentifier records the identifier child of n as a namespace
// binding: `* as m` and `m = require("y")`.
func (r *importReader) bindFirstIdentifier(n *ts.Node, spec string) {
	for _, child := range treesitter.NamedChildren(n) {
		id := child
		if r.g.kindOf(&id) == kindIdentifier {
			r.bind(&id, spec, namespaceName)
			return
		}
	}
}

// readNamedImports records a `{ a, b as c }` list under the local names.
func (r *importReader) readNamedImports(list *ts.Node, spec string) {
	for _, child := range treesitter.NamedChildren(list) {
		n := child
		if r.g.kindOf(&n) != kindImportSpecifier {
			continue
		}
		name := n.ChildByFieldId(r.g.fields.name)
		local := n.ChildByFieldId(r.g.fields.alias)
		if local == nil {
			local = name
		}
		r.bind(local, spec, treesitter.Text(name, r.src))
	}
}

// bind records local as a binding of the exported name imported.
func (r *importReader) bind(local *ts.Node, spec, imported string) {
	name := treesitter.Text(local, r.src)
	if name == "" {
		return
	}
	r.module.addImport(name, importBinding{specifier: spec, imported: imported, at: treesitter.SpanOf(local)})
}
