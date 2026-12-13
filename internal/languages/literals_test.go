package languages

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// moduleRoot is the repository root relative to this package.
var moduleRoot = filepath.Join("..", "..")

// skippedDirs are never walked: build output, fixtures and dependencies.
// Hidden directories are skipped as well, so a nested checkout under
// .claude/ or an editor's cache does not count as part of the module.
var skippedDirs = map[string]bool{"bin": true, "testdata": true, "vendor": true}

// skipDir reports whether a directory called name is outside the module's
// own sources.
func skipDir(name string) bool {
	return skippedDirs[name] || strings.HasPrefix(name, ".")
}

// TestLiterals is FR-9: vocabulary ids appear as string literals only where
// they are defined, and no language table regrows outside the language
// directories. make check-literals runs it.
func TestLiterals(t *testing.T) {
	forbidden := forbiddenLiterals()
	fset := token.NewFileSet()
	var violations []string
	for _, rel := range moduleSources(t) {
		file, err := parser.ParseFile(fset, filepath.Join(moduleRoot, rel), nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		violations = append(violations, inspect(fset, file, rel, forbidden)...)
	}
	if len(violations) > 0 {
		t.Errorf("vocabulary literals or language tables outside their home:\n  %s",
			strings.Join(violations, "\n  "))
	}
}

// moduleSources lists the module's non-test Go files, slash-separated and
// relative to the module root. The root itself is always walked, even
// though its relative name starts with a dot.
func moduleSources(t *testing.T) []string {
	t.Helper()
	var sources []string
	err := filepath.WalkDir(moduleRoot, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && p != moduleRoot && skipDir(entry.Name()) {
			return filepath.SkipDir
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			rel, relErr := filepath.Rel(moduleRoot, p)
			sources = append(sources, filepath.ToSlash(rel))
			return relErr
		}
		return nil
	})
	require.NoError(t, err)
	return sources
}

// inspect collects the violations of one file.
func inspect(fset *token.FileSet, file *ast.File, rel string, forbidden map[string]bool) []string {
	var out []string
	report := func(pos token.Pos, msg string) {
		out = append(out, rel+":"+strconv.Itoa(fset.Position(pos).Line)+": "+msg)
	}
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !forbiddenConcreteAnalyzerImport(rel, importPath) {
			continue
		}
		report(imp.Path.Pos(), "concrete analyzer import belongs in internal/languages or its own directory")
	}
	tags := map[*ast.BasicLit]bool{}
	inConfig := file.Name.Name == "config"
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			if n.Tag != nil {
				tags[n.Tag] = true
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING || tags[n] || literalExempt(rel) {
				return true
			}
			if v, err := strconv.Unquote(n.Value); err == nil && forbidden[v] {
				report(n.Pos(), "vocabulary literal "+n.Value+" belongs in vocabulary.go or a spec.go")
			}
		case *ast.CompositeLit:
			if isLanguageTable(n, inConfig) && !languageDir(rel) {
				report(n.Pos(), "language-keyed table; put the data in each language's spec")
			}
		}
		return true
	})
	return out
}

// TestLiteralsHelpers pins the exemptions so a rename of the spec file or
// the registry directory is noticed.
func TestLiteralsHelpers(t *testing.T) {
	require.True(t, literalExempt("internal/config/vocabulary.go"))
	require.True(t, literalExempt("internal/analyze/kotlin/spec.go"))
	require.True(t, literalExempt("internal/analyze/typescript/stdlib.go"))
	require.True(t, literalExempt("internal/analyze/typescript/parser.go"))
	require.False(t, literalExempt("internal/analyze/kotlin/analyzer.go"))
	require.False(t, literalExempt("internal/detect/languages.go"))

	require.True(t, languageDir("internal/languages/languages.go"))
	require.True(t, languageDir("internal/analyze/kotlin/analyzer.go"))
	require.True(t, languageDir("internal/analyze/internal/jvm/jvm.go"))
	require.False(t, languageDir("internal/analyze/analyze.go"))
	require.False(t, languageDir("internal/prompt/init_form.go"))

	require.True(t, skipDir(".git"))
	require.True(t, skipDir(".claude"))
	require.True(t, skipDir("testdata"))
	require.False(t, skipDir("internal"))

	_, err := os.Stat(filepath.Join(moduleRoot, "go.mod"))
	require.NoError(t, err, "moduleRoot must be the repository root")
	require.Contains(t, moduleSources(t), "internal/analyze/analyze.go", "the walk must reach the module's sources")
}
