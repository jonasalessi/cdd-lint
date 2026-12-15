package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// topLevel is the first pass over the direct children of program: the
// imports, the declarations the project table needs, and the statements
// that hold code. Its nodes are valid only while the tree is open.
type topLevel struct {
	g          *grammar
	src        []byte
	path       string
	module     *moduleScope
	decls      *declarations
	exports    *exportLists
	statements []statement
}

// statement is one top-level statement that holds code, with the type it
// declares when it declares one.
type statement struct {
	node      ts.Node
	owner     *typeOwner
	line, col int
}

// readTopLevel reads the imports first, so an export clause that re-exports
// an imported name finds it whatever the statement order.
func readTopLevel(g *grammar, root *ts.Node, src []byte, path string) *topLevel {
	t := newTopLevel(g, src, path)
	imports := &importReader{g: g, src: src, module: t.module}
	children := treesitter.NamedChildren(root)
	for i := range children {
		if g.kindOf(&children[i]) == kindImportStatement {
			imports.read(&children[i])
		}
	}
	for i := range children {
		t.read(&children[i])
	}
	return t
}

// newTopLevel returns the empty first pass of the file at path.
func newTopLevel(g *grammar, src []byte, path string) *topLevel {
	module := newModuleScope()
	decls := &declarations{g: g, src: src, path: path, module: module}
	return &topLevel{
		g: g, src: src, path: path, module: module, decls: decls,
		exports: &exportLists{g: g, src: src, module: module, decls: decls},
	}
}

// read records one top-level statement other than an import.
func (t *topLevel) read(n *ts.Node) {
	switch t.g.kindOf(n) {
	case kindComment, kindEmptyStatement, kindImportStatement:
		return
	case kindExportStatement:
		t.readExport(n)
	default:
		t.addStatement(n, n, t.decls.declare(n))
	}
}

// addStatement records stmt as code. A type statement is located at its
// declaration, which skips a leading `export`.
func (t *topLevel) addStatement(stmt, decl *ts.Node, owner *typeOwner) {
	at := stmt
	if owner != nil {
		at = decl
	}
	line, col := treesitter.Position(at)
	t.statements = append(t.statements, statement{node: *stmt, owner: owner, line: line, col: col})
}
