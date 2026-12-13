package golang

import "go/ast"

// referenceFilter tells the identifiers that refer to something from the
// ones that declare or select a name: the name of a field, a parameter, a
// function, a type or a var being declared, the left side of an assignment,
// a label, the field key of a composite literal, and the selected name of
// `x.Name`. A field or a method with the name of a type is not a reference
// to it. Rules see a parent before its children, so the parent marks them.
type referenceFilter struct {
	declared map[*ast.Ident]bool
}

// newReferenceFilter returns a filter that has marked nothing yet.
func newReferenceFilter() *referenceFilter {
	return &referenceFilter{declared: map[*ast.Ident]bool{}}
}

// isReference reports whether id refers to a name.
func (f *referenceFilter) isReference(id *ast.Ident) bool {
	return !f.declared[id]
}

// skip marks ids as not references.
func (f *referenceFilter) skip(ids ...*ast.Ident) {
	for _, id := range ids {
		if id != nil {
			f.declared[id] = true
		}
	}
}

// observe marks the non-reference identifiers that n holds.
func (f *referenceFilter) observe(n ast.Node) {
	switch n := n.(type) {
	case *ast.Field:
		f.skip(n.Names...)
	case *ast.FuncDecl:
		f.skip(n.Name)
	case *ast.TypeSpec:
		f.skip(n.Name)
	case *ast.ValueSpec:
		f.skip(n.Names...)
	case *ast.SelectorExpr:
		f.skip(n.Sel)
	default:
		f.observeStatement(n)
	}
}

// observeStatement marks the names a statement or a literal binds.
func (f *referenceFilter) observeStatement(n ast.Node) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		f.skip(identsOf(n.Lhs)...)
	case *ast.RangeStmt:
		f.skip(identsOf([]ast.Expr{n.Key, n.Value})...)
	case *ast.LabeledStmt:
		f.skip(n.Label)
	case *ast.BranchStmt:
		f.skip(n.Label)
	case *ast.CompositeLit:
		f.skip(fieldKeys(n)...)
	}
}

// identsOf returns the expressions of exprs that are plain identifiers.
func identsOf(exprs []ast.Expr) []*ast.Ident {
	var out []*ast.Ident
	for _, e := range exprs {
		if id, ok := e.(*ast.Ident); ok {
			out = append(out, id)
		}
	}
	return out
}

// fieldKeys returns the identifier keys of a composite literal, which name
// struct fields. A map key is a value and is never a plain type name.
func fieldKeys(lit *ast.CompositeLit) []*ast.Ident {
	var keys []ast.Expr
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			keys = append(keys, kv.Key)
		}
	}
	return identsOf(keys)
}
