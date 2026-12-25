package prompt

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Synthetic languages. alpha is Go-like with its own branch wording; beta
// and gamma are JVM-like and share their exclude globs; delta has no display name and no package example.
const (
	langAlpha config.Language = "alpha"
	langBeta  config.Language = "beta"
	langGamma config.Language = "gamma"
	langDelta config.Language = "delta"
)

func noPackages(context.Context, string) ([]string, error) { return nil, nil }

func alphaSpec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             langAlpha,
		DisplayName:    "Alpha",
		Extensions:     []string{".alpha"},
		Items:          []config.ItemID{config.ItemConditionalBranch, config.ItemErrorCheck, config.ItemLoop},
		Defaults:       config.Defaults{Unit: config.UnitType, Exclude: []string{"**/vendor/**"}},
		Descriptions:   map[config.ItemID]string{config.ItemConditionalBranch: "if, else if, else"},
		PackageExample: "example.com/acme/api",
		DetectPackages: noPackages,
	}
}

func betaSpec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             langBeta,
		DisplayName:    "Beta",
		Extensions:     []string{".beta"},
		Items:          []config.ItemID{config.ItemConditionalBranch, config.ItemInheritance},
		Defaults:       config.Defaults{Exclude: []string{"**/target/**", "**/build/**"}},
		PackageExample: "com.acme.app",
		DetectPackages: noPackages,
	}
}

func gammaSpec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:             langGamma,
		DisplayName:    "Gamma",
		Extensions:     []string{".gamma"},
		Items:          []config.ItemID{config.ItemConditionalBranch, config.ItemInheritance},
		Defaults:       config.Defaults{Exclude: []string{"**/target/**", "**/build/**"}},
		PackageExample: "com.acme.app",
		DetectPackages: noPackages,
	}
}

func deltaSpec() config.LanguageSpec {
	return config.LanguageSpec{ID: langDelta, Extensions: []string{".delta"}, DetectPackages: noPackages}
}

func testSpecs() []config.LanguageSpec {
	return []config.LanguageSpec{alphaSpec(), betaSpec(), gammaSpec(), deltaSpec()}
}
