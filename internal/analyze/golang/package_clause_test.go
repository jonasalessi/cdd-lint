package golang

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// moneyKit is a package whose clause, money, differs from its directory.
var moneyKit = map[string]string{
	"lib/moneykit/money.go": "package money\n\ntype Money struct{}\n",
	"app/a.go": pkg("import \"" + testModule + "/lib/moneykit\"\n\n" +
		"type T struct{ m money.Money }\n"),
}

func TestImportWithoutAliasBindsThePackageClauseName(t *testing.T) {
	res := runGo(t, moneyKit)

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{config.ItemContextualCoupling: 1})
}

func TestIgnoredBuildFileAndExternalTestDoNotNameThePackage(t *testing.T) {
	files := map[string]string{
		"lib/moneykit/gen.go":        "//go:build ignore\n\npackage main\n\nfunc main() {}\n",
		"lib/moneykit/a_test.go":     "package money_test\n\nfunc helper() {}\n",
		"lib/moneykit/money_test.go": "package money\n\nfunc check() {}\n",
	}
	maps.Copy(files, moneyKit)

	res := runGo(t, files)

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{config.ItemContextualCoupling: 1})
}

func TestPackageClauseIsADeclarationExceptForAnExternalTest(t *testing.T) {
	for path, want := range map[string]bool{"lib/a.go": true, "lib/a_test.go": false} {
		src := "package lib\n"
		if !want {
			src = "package lib_test\n"
		}
		facts, err := NewAnalyzer(analyze.Options{Root: t.TempDir()}).Collect(t.Context(),
			analyze.CollectInput{Path: path, Src: []byte(src + "\nfunc f() {}\n")})

		require.NoError(t, err)
		assert.Equal(t, want, hasPackageClause(facts), path)
	}
}

// hasPackageClause reports whether facts hold a package clause declaration.
func hasPackageClause(facts analyze.Facts) bool {
	for _, d := range facts.Declarations {
		if d.Kind == declPackage {
			return true
		}
	}
	return false
}

func TestBuildIgnoredNeedsTheIgnoreTag(t *testing.T) {
	for header, want := range map[string]bool{
		"//go:build ignore\n\n":              true,
		"// +build ignore\n\n":               true,
		"// Tool.\n//go:build ignore && x\n": true,
		"//go:build linux\n\n":               false,
		"//go:build !ignore\n\n":             false,
		"//go:build ignore || linux\n\n":     false,
		"// Package lib does a thing.\n":     false,
		"":                                   false,
	} {
		assert.Equal(t, want, buildIgnored([]byte(header)), "%q", header)
	}
}
