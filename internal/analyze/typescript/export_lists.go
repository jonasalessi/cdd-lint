package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// exportLists records the export lines that hold no code as table entries:
// `export { a as b }`, with or without a source, and `export * from`.
type exportLists struct {
	g      *grammar
	src    []byte
	module *moduleScope
	decls  *declarations
}

// readReexport records `export * from`, `export * as ns from` and
// `export { a as b } from`.
func (e *exportLists) readReexport(n *ts.Node, spec string) {
	for _, child := range treesitter.NamedChildren(n) {
		c := child
		switch e.g.kindOf(&c) {
		case kindNamespaceExport:
			namespace := treesitter.Text(treesitter.FirstNamedChild(&c), e.src)
			e.decls.addReexport(namespace, reexportRef(spec, namespaceName))
			return
		case kindExportClause:
			e.readExportSpecifiers(&c, spec)
			return
		}
	}
	e.decls.addReexport(namespaceName, reexportRef(spec, namespaceName))
}

// readExportList records `export { a, b as c }` without a source. It
// reports false when n holds no export clause.
func (e *exportLists) readExportList(n *ts.Node) bool {
	for _, child := range treesitter.NamedChildren(n) {
		c := child
		if e.g.kindOf(&c) == kindExportClause {
			e.readExportSpecifiers(&c, "")
			return true
		}
	}
	return false
}

// readExportSpecifiers records each specifier of an export clause. From a
// source, each is a re-export; without one, only an alias or an imported
// name needs an entry, since a local declaration is already in the table.
func (e *exportLists) readExportSpecifiers(clause *ts.Node, spec string) {
	for _, child := range treesitter.NamedChildren(clause) {
		c := child
		if e.g.kindOf(&c) != kindExportSpecifier {
			continue
		}
		name := treesitter.Text(c.ChildByFieldId(e.g.fields.name), e.src)
		exported := treesitter.Text(c.ChildByFieldId(e.g.fields.alias), e.src)
		e.addExportSpecifier(spec, name, exported)
	}
}

// addExportSpecifier records one `name as exported` of an export clause.
func (e *exportLists) addExportSpecifier(spec, name, exported string) {
	if exported == "" {
		exported = name
	}
	if spec != "" {
		e.decls.addReexport(exported, reexportRef(spec, name))
		return
	}
	if _, imported := e.module.imports[name]; imported || exported != name {
		e.decls.addReexport(exported, e.localRef(name))
	}
}

// localRef is the re-export target of a module-level name: the module and
// the name it is imported under, or the file's own declaration.
func (e *exportLists) localRef(name string) string {
	if b, ok := e.module.imports[name]; ok {
		return reexportRef(b.specifier, b.imported)
	}
	return reexportRef("", name)
}
