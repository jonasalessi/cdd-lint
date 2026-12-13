package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// readExport records one export statement. An exported declaration and a
// default-exported expression are code; a re-export and an export list are
// export lines, like import lines, and hold no code.
func (t *topLevel) readExport(n *ts.Node) {
	if decl := n.ChildByFieldId(t.g.fields.declaration); decl != nil {
		t.readExportedDeclaration(n, decl)
		return
	}
	if value := n.ChildByFieldId(t.g.fields.value); value != nil {
		t.readDefaultValue(n, value)
		return
	}
	if spec := specifierOf(t.g, n, t.src); spec != "" {
		t.exports.readReexport(n, spec)
		return
	}
	if t.exports.readExportList(n) {
		return
	}
	t.addStatement(n, n, nil)
}

// readExportedDeclaration records `export <declaration>` and, for
// `export default <declaration>`, the default export.
func (t *topLevel) readExportedDeclaration(n, decl *ts.Node) {
	owner := t.decls.declare(decl)
	if hasDefaultToken(n) {
		t.addDefaultDeclaration(decl, owner)
	}
	t.addStatement(n, decl, owner)
}

// addDefaultDeclaration records `export default <declaration>`. A named
// declaration is re-exported as default, so a type keeps one identity,
// file#Name, whether it is imported by default or by name.
func (t *topLevel) addDefaultDeclaration(decl *ts.Node, owner *typeOwner) {
	if name := t.decls.nameOf(decl); name != "" {
		t.decls.addReexport(exportDefault, reexportRef("", name))
		return
	}
	t.decls.addDefault(defaultOfDeclaration(t.g, decl, owner))
}

// readDefaultValue records `export default <expression>`. A bare name is
// an export line that re-exports a declaration or an import; any other
// expression is code.
func (t *topLevel) readDefaultValue(n, value *ts.Node) {
	if t.g.kindOf(value) == kindIdentifier {
		t.decls.addReexport(exportDefault, t.exports.localRef(treesitter.Text(value, t.src)))
		return
	}
	t.decls.addDefault(defaultOfValue(t.g, value))
	t.addStatement(n, n, nil)
}

// hasDefaultToken reports whether an export statement says `default`.
func hasDefaultToken(n *ts.Node) bool {
	for i := uint(0); i < n.ChildCount(); i++ {
		if c := n.Child(i); c != nil && !c.IsNamed() && c.Kind() == tokenDefault {
			return true
		}
	}
	return false
}

// defaultOfDeclaration is the table entry `export default` gives decl.
func defaultOfDeclaration(g *grammar, decl *ts.Node, owner *typeOwner) topDecl {
	if owner != nil {
		return topDecl{kind: analyze.DeclType, typeKind: owner.kind, binding: bound(bindingType)}
	}
	if k := g.kindOf(decl); k == kindFunctionDeclaration || k == kindGeneratorFunctionDeclaration ||
		k == kindFunctionSignature {
		return topDecl{kind: analyze.DeclFunction, binding: bound(bindingFunction)}
	}
	return topDecl{kind: analyze.DeclConstant}
}

// defaultOfValue is the table entry `export default <value>` gives.
func defaultOfValue(g *grammar, value *ts.Node) topDecl {
	if g.kindOf(value) == kindClass {
		return topDecl{kind: analyze.DeclType, typeKind: unitClass, binding: bound(bindingType)}
	}
	return variableDecl(bound(bindingOfValue(g, value)))
}
