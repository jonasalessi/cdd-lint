package golang

import (
	"go/ast"
	"go/token"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// embedding sights each embedded field of a struct and each embedded
// interface. The embedded type counts as coupling through its name, like
// any other reference; embedding is never inheritance in Go.
type embedding struct {
	rec *recorder
}

// visit sights the embedded types n declares.
func (e *embedding) visit(n ast.Node, _ ancestry) {
	switch n := n.(type) {
	case *ast.StructType:
		e.sightUnnamed(n.Fields)
	case *ast.InterfaceType:
		e.sightUnnamed(n.Methods)
	}
}

// sightUnnamed sights each element without a name that is not a type term.
func (e *embedding) sightUnnamed(fields *ast.FieldList) {
	for _, field := range fields.List {
		if field.Names == nil && !isTypeTerm(field.Type) {
			e.rec.sight(config.ConstructEmbedding, field.Type.Pos())
		}
	}
}

// isTypeTerm reports whether an unnamed interface element is a type term
// (`~T`, `A | B`) rather than an embedded interface.
func isTypeTerm(n ast.Expr) bool {
	switch e := n.(type) {
	case *ast.BinaryExpr:
		return e.Op == token.OR
	case *ast.UnaryExpr:
		return e.Op == token.TILDE
	}
	return false
}
