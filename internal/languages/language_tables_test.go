package languages

import (
	"go/ast"
	"path"
	"strings"
)

// isLanguageTable matches a non-empty map[config.Language]… literal, or
// map[Language]… inside package config.
func isLanguageTable(lit *ast.CompositeLit, inConfig bool) bool {
	m, ok := lit.Type.(*ast.MapType)
	if !ok || len(lit.Elts) == 0 {
		return false
	}
	switch key := m.Key.(type) {
	case *ast.SelectorExpr:
		pkg, ok := key.X.(*ast.Ident)
		return ok && pkg.Name == "config" && key.Sel.Name == "Language"
	case *ast.Ident:
		return inConfig && key.Name == "Language"
	}
	return false
}

// languageDir reports whether rel lives where language knowledge belongs:
// the registry or a language directory.
func languageDir(rel string) bool {
	if strings.HasPrefix(rel, "internal/languages/") {
		return true
	}
	dir := path.Dir(rel)
	return strings.HasPrefix(dir, "internal/analyze/") && dir != "internal/analyze"
}
