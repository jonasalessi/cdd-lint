package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// declarations records the module-level names a file declares and its
// entries in the project table: its top-level declarations, its default
// export and its re-exports.
type declarations struct {
	g       *grammar
	src     []byte
	path    string
	module  *moduleScope
	entries []analyze.Declaration
}

// declare records the names decl declares and returns the type it
// declares, nil when it declares none. A namespace is a value. The body of
// `declare module "m"` and of `declare global` declares nothing in the
// file.
func (d *declarations) declare(decl *ts.Node) *typeOwner {
	switch k := d.g.kindOf(decl); k {
	case kindClassDeclaration, kindAbstractClassDeclaration, kindInterfaceDeclaration,
		kindEnumDeclaration, kindTypeAliasDeclaration:
		return d.declareType(decl, typeKindOf(k), isFunctionAliasOf(d.g, decl))
	case kindAmbientDeclaration:
		return d.declare(treesitter.FirstNamedChild(decl))
	case kindFunctionDeclaration, kindGeneratorFunctionDeclaration, kindFunctionSignature:
		d.add(d.nameOf(decl), topDecl{kind: analyze.DeclFunction, binding: bound(bindingFunction)})
	case kindLexicalDeclaration, kindVariableDeclaration:
		d.declareVariables(decl)
	case kindInternalModule:
		d.add(d.nameOf(decl), topDecl{kind: analyze.DeclConstant, binding: bound(bindingValue)})
	}
	return nil
}

// declareType records a top-level type and returns it as a unit owner.
func (d *declarations) declareType(decl *ts.Node, typeKind string, functionAlias bool) *typeOwner {
	name := d.nameOf(decl)
	d.add(name, topDecl{
		kind: analyze.DeclType, typeKind: typeKind, binding: bound(bindingType), functionAlias: functionAlias,
	})
	return &typeOwner{name: name, kind: typeKind}
}

// declareVariables records each name a top-level const, let or var binds:
// a function when its initializer is one, a constant otherwise.
func (d *declarations) declareVariables(decl *ts.Node) {
	for _, child := range treesitter.NamedChildren(decl) {
		declarator := child
		if d.g.kindOf(&declarator) != kindVariableDeclarator {
			continue
		}
		binding := bindingOfDeclarator(d.g, &declarator, d.src)
		for _, name := range bindingNames(d.g, declarator.ChildByFieldId(d.g.fields.name)) {
			d.add(treesitter.Text(&name, d.src), variableDecl(binding))
		}
	}
}

// add records one module-level name and its table entry.
func (d *declarations) add(name string, decl topDecl) {
	if name == "" {
		return
	}
	d.module.declare(name, decl)
	d.entries = append(d.entries, analyze.Declaration{Scope: d.path, Name: name, Kind: decl.kind, Ref: declRef(decl)})
}

// addDefault records the default export in the table only: the name
// default is never a module-level name of the file itself.
func (d *declarations) addDefault(decl topDecl) {
	d.entries = append(d.entries,
		analyze.Declaration{Scope: d.path, Name: exportDefault, Kind: decl.kind, Ref: declRef(decl)})
}

// addReexport records one re-export in the table.
func (d *declarations) addReexport(name, ref string) {
	if name == "" {
		return
	}
	d.entries = append(d.entries, analyze.Declaration{Scope: d.path, Name: name, Kind: analyze.DeclReexport, Ref: ref})
}

// nameOf returns the text of the name field of n.
func (d *declarations) nameOf(n *ts.Node) string {
	return treesitter.Text(n.ChildByFieldId(d.g.fields.name), d.src)
}

// variableDecl is the declaration of a variable bound as binding.
func variableDecl(binding bindingInfo) topDecl {
	if binding.kind == bindingFunction {
		return topDecl{kind: analyze.DeclFunction, binding: binding}
	}
	return topDecl{kind: analyze.DeclConstant, binding: binding}
}

// isFunctionAliasOf reports whether decl is a type alias of a function
// type, `type T = (...) => R`.
func isFunctionAliasOf(g *grammar, decl *ts.Node) bool {
	return g.kindOf(decl) == kindTypeAliasDeclaration && g.kindOf(field(decl, g.fields.value)) == kindFunctionType
}

// typeKindOf maps a type declaration kind onto the unit kind it reports.
func typeKindOf(k kind) string {
	switch k {
	case kindInterfaceDeclaration:
		return unitInterface
	case kindEnumDeclaration:
		return unitEnum
	case kindTypeAliasDeclaration:
		return unitAlias
	default:
		return unitClass
	}
}
