package initcmd

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Synthetic languages. alpha is Go-like (type units, error_check, no
// exceptions); beta and gamma are JVM-like and share their globs.
const (
	langAlpha config.Language = "alpha"
	langBeta  config.Language = "beta"
	langGamma config.Language = "gamma"
)

func noPackages(context.Context, string) ([]string, error) { return nil, nil }

func one() config.ItemSetting {
	return config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
}

func alphaSpec() config.LanguageSpec {
	return config.LanguageSpec{
		ID:          langAlpha,
		DisplayName: "Alpha",
		Extensions:  []string{".alpha"},
		Items: []config.ItemID{
			config.ItemConditionalBranch, config.ItemErrorCheck, config.ItemLoop,
			config.ItemContextualCoupling, config.ItemFunctionArgument, config.ItemLocalVariable,
		},
		Defaults: config.Defaults{
			Unit: config.UnitType, Limit: 7, TestLimit: 10,
			Tests:   []string{"**/*_test.alpha"},
			Exclude: []string{"**/vendor/**"},
			Items: map[config.ItemID]config.ItemSetting{
				config.ItemConditionalBranch: one(), config.ItemErrorCheck: one(), config.ItemLoop: one(),
				config.ItemContextualCoupling: one(),
				config.ItemFunctionArgument:   {Points: 1, AppliesTo: config.SideProduction},
			},
		},
		PackageExample: "example.com/acme/api",
		DetectPackages: noPackages,
	}
}

func jvmSpec(id config.Language) config.LanguageSpec {
	return config.LanguageSpec{
		ID:          id,
		DisplayName: string(id),
		Extensions:  []string{"." + string(id)},
		Items: []config.ItemID{
			config.ItemConditionalBranch, config.ItemSwitchCase, config.ItemExceptionHandling,
			config.ItemInheritance,
		},
		Defaults: config.Defaults{
			Unit: config.UnitFile, Limit: 7, TestLimit: 10,
			Tests:   []string{"**/src/test/**"},
			Exclude: []string{"**/build/**", "**/target/**"},
			Items: map[config.ItemID]config.ItemSetting{
				config.ItemConditionalBranch: one(), config.ItemSwitchCase: one(), config.ItemExceptionHandling: one(),
			},
		},
		PackageExample: "com.acme.app",
		DetectPackages: noPackages,
	}
}

func betaSpec() config.LanguageSpec  { return jvmSpec(langBeta) }
func gammaSpec() config.LanguageSpec { return jvmSpec(langGamma) }

func testSpecs() []config.LanguageSpec {
	return []config.LanguageSpec{alphaSpec(), betaSpec(), gammaSpec()}
}
