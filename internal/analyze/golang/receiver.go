package golang

import (
	"go/ast"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// memberOwners lists, once each, the receiver types of the methods of a file.
func memberOwners(src *source) []analyze.UnitKey {
	var out []analyze.UnitKey
	seen := map[string]bool{}
	for _, decl := range src.file.Decls {
		if owner := ownerOf(decl); owner != "" && !seen[owner] {
			seen[owner] = true
			out = append(out, analyze.UnitKey{Scope: src.scope, Name: owner})
		}
	}
	return out
}

// ownerOf returns the receiver type of a method declaration, or "".
func ownerOf(decl ast.Decl) string {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv == nil {
		return ""
	}
	return receiverName(fn)
}

// receiverName returns the base type a method belongs to, unwrapping the
// pointer, the parentheses and the type arguments of a generic receiver. A
// receiver that holds no identifier names no type and yields "".
func receiverName(fn *ast.FuncDecl) string {
	if len(fn.Recv.List) == 0 {
		return ""
	}
	if id, ok := baseType(fn.Recv.List[0].Type).(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// baseType unwraps a pointer, parentheses and type arguments around a type
// expression.
func baseType(expr ast.Expr) ast.Expr {
	for {
		switch t := expr.(type) {
		case *ast.StarExpr:
			expr = t.X
		case *ast.ParenExpr:
			expr = t.X
		case *ast.IndexExpr:
			expr = t.X
		case *ast.IndexListExpr:
			expr = t.X
		default:
			return expr
		}
	}
}
