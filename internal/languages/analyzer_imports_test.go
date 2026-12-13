package languages

import (
	"go/parser"
	"go/token"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// analyzerImportPrefix is the import path every concrete analyzer package
// starts with.
const analyzerImportPrefix = "github.com/jonasalessi/cdd-lint/internal/analyze/"

// forbiddenConcreteAnalyzerImport reports whether rel imports a concrete
// language analyzer outside the registry or that analyzer's own directory.
func forbiddenConcreteAnalyzerImport(rel, importPath string) bool {
	analyzer, ok := strings.CutPrefix(importPath, analyzerImportPrefix)
	if !ok || analyzer == "" || strings.Contains(analyzer, "/") {
		return false
	}
	if strings.HasPrefix(rel, "internal/languages/") {
		return false
	}
	return path.Dir(rel) != "internal/analyze/"+analyzer
}

// TestInspectRejectsConcreteAnalyzerImportsOutsideTheirBoundaries pins where
// a concrete analyzer may be imported.
func TestInspectRejectsConcreteAnalyzerImportsOutsideTheirBoundaries(t *testing.T) {
	tests := map[string]struct {
		rel        string
		importPath string
		violation  bool
	}{
		"command cannot import a concrete analyzer": {
			rel:        "cmd/check.go",
			importPath: "github.com/jonasalessi/cdd-lint/internal/analyze/typescript",
			violation:  true,
		},
		"registry can import a concrete analyzer": {
			rel:        "internal/languages/languages.go",
			importPath: "github.com/jonasalessi/cdd-lint/internal/analyze/typescript",
		},
		"analyzer can import its own package": {
			rel:        "internal/analyze/typescript/helper.go",
			importPath: "github.com/jonasalessi/cdd-lint/internal/analyze/typescript",
		},
		"other analyzers cannot import a concrete analyzer": {
			rel:        "internal/analyze/java/helper.go",
			importPath: "github.com/jonasalessi/cdd-lint/internal/analyze/typescript",
			violation:  true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(
				fset,
				tt.rel,
				"package test\nimport _ \""+tt.importPath+"\"\n",
				parser.SkipObjectResolution,
			)
			require.NoError(t, err)

			violations := inspect(fset, file, tt.rel, nil)
			assert.Equal(t, tt.violation, len(violations) > 0, violations)
		})
	}
}
