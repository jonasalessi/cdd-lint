package initcmd

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func alphaAnswers() Answers {
	return Answers{Languages: []config.Language{langAlpha}, DefaultExcludes: true}
}

func TestBuildWritesTheLanguageDefaults(t *testing.T) {
	cfg, warnings, err := Build(alphaAnswers(), testSpecs())
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, config.SchemaVersion, cfg.Version)
	assert.Equal(t, config.ProjectGreenfield, cfg.ProjectType)
	assert.Equal(t, config.ModeStrictAll, cfg.Enforcement.LegacyMode)
	assert.True(t, cfg.Enforcement.BlockOnCI)
	assert.Equal(t, config.DefaultTimeout(), cfg.Timeout)
	assert.Equal(t, config.FormatConsole, cfg.Reporter.Format)
	assert.True(t, cfg.InternalCoupling.AutoDetect)
	assert.Empty(t, cfg.Include)
	assert.Equal(t, []string{"**/vendor/**"}, cfg.Exclude)
	assert.Equal(t, []string{"**/*_test.alpha"}, cfg.Tests)
	assert.Equal(t, config.UnitType, cfg.Units[langAlpha])
	assert.Equal(t, config.PatternItems{{Pattern: config.PatternAll, Items: alphaSpec().Defaults.Items}},
		cfg.Items[langAlpha])
	assert.Equal(t, config.PatternLimits{{Pattern: config.PatternAll, Limit: 7}}, cfg.ICPLimits[langAlpha])
	assert.Equal(t, config.PatternLimits{{Pattern: config.PatternAll, Limit: 10}}, cfg.TestICPLimits[langAlpha])
}

func TestBuildProjectTypeRules(t *testing.T) {
	tests := map[string]struct {
		projectType, legacyMode string
		wantMode                string
		wantBlock               bool
		wantLimit               int
		wantWarning             string
	}{
		"greenfield forces strict_all and block_on_ci": {
			projectType: config.ProjectGreenfield,
			wantMode:    config.ModeStrictAll, wantBlock: true, wantLimit: 7,
		},
		"greenfield ignores another mode with a warning": {
			projectType: config.ProjectGreenfield, legacyMode: config.ModeBoyScout,
			wantMode: config.ModeStrictAll, wantBlock: true, wantLimit: 7,
			wantWarning: "only applies to legacy",
		},
		"legacy defaults to strict_on_new_only": {
			projectType: config.ProjectLegacy,
			wantMode:    config.ModeStrictOnNewOnly, wantBlock: true, wantLimit: 25,
		},
		"measure_only turns blocking off": {
			projectType: config.ProjectLegacy, legacyMode: config.ModeMeasureOnly,
			wantMode: config.ModeMeasureOnly, wantLimit: 25,
		},
		"boy_scout warns": {
			projectType: config.ProjectLegacy, legacyMode: config.ModeBoyScout,
			wantMode: config.ModeBoyScout, wantBlock: true, wantLimit: 25,
			wantWarning: "baseline store",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := alphaAnswers()
			a.ProjectType, a.LegacyMode = tt.projectType, tt.legacyMode
			cfg, warnings, err := Build(a, testSpecs())
			require.NoError(t, err)
			assert.Equal(t, tt.wantMode, cfg.Enforcement.LegacyMode)
			assert.Equal(t, tt.wantBlock, cfg.Enforcement.BlockOnCI)
			assert.Equal(t, tt.wantLimit, cfg.ICPLimits[langAlpha][0].Limit)
			if tt.wantWarning == "" {
				assert.Empty(t, warnings)
				return
			}
			require.Len(t, warnings, 1)
			assert.Contains(t, warnings[0], tt.wantWarning)
		})
	}
}

func TestBuildLegacyWritesNoTestLimit(t *testing.T) {
	a := alphaAnswers()
	a.ProjectType = config.ProjectLegacy
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Empty(t, cfg.TestICPLimits, "the production limit applies to tests")
	assert.Equal(t, []string{"**/*_test.alpha"}, cfg.Tests, "tests are still told apart")
}

func TestBuildLimit(t *testing.T) {
	t.Run("outside the band warns but is accepted", func(t *testing.T) {
		a := alphaAnswers()
		a.Limit = 50
		cfg, warnings, err := Build(a, testSpecs())
		require.NoError(t, err)
		assert.Equal(t, 50, cfg.ICPLimits[langAlpha][0].Limit)
		require.Len(t, warnings, 1)
		assert.Contains(t, warnings[0], "outside the greenfield band 7-14")
	})
	t.Run("below 1 is an error", func(t *testing.T) {
		a := alphaAnswers()
		a.Limit = -3
		_, _, err := Build(a, testSpecs())
		assert.ErrorContains(t, err, "at least 1")
	})
}

func TestBuildVocabularyErrors(t *testing.T) {
	tests := map[string]struct {
		mutate  func(*Answers)
		wantErr string
	}{
		"no languages":     {func(a *Answers) { a.Languages = nil }, "at least one language"},
		"unknown language": {func(a *Answers) { a.Languages = []config.Language{"rust"} }, `"rust"`},
		"unknown project type": {
			func(a *Answers) { a.ProjectType = "brownfield" }, `"brownfield"`,
		},
		"unknown legacy mode": {
			func(a *Answers) { a.ProjectType = config.ProjectLegacy; a.LegacyMode = "yolo" }, `"yolo"`,
		},
		"unknown item": {
			func(a *Answers) { a.Items = []config.ItemID{"karma", config.ItemLoop} }, `item "karma" is not one of`,
		},
		"points for unknown item": {
			func(a *Answers) { a.Points = map[config.ItemID]int{"karma": 1} }, `"karma"`,
		},
		"points for unselected item": {
			func(a *Answers) { a.Points = map[config.ItemID]int{config.ItemLocalVariable: 1} },
			"which no selected language counts",
		},
		"negative points": {
			func(a *Answers) { a.Points = map[config.ItemID]int{config.ItemLoop: -1} }, "must be 0 or more",
		},
		"negative timeout": {func(a *Answers) { a.Timeout = -time.Second }, "must not be negative"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := alphaAnswers()
			tt.mutate(&a)
			_, _, err := Build(a, testSpecs())
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestBuildNoItemForALanguage(t *testing.T) {
	a := alphaAnswers()
	a.Items = []config.ItemID{config.ItemExceptionHandling}
	_, _, err := Build(a, testSpecs())
	var none ErrNoItems
	require.ErrorAs(t, err, &none)
	assert.Equal(t, langAlpha, none.Language)
	assert.EqualError(t, err, "alpha is left with no item it supports; pick at least one")
	assert.False(t, errors.Is(err, ErrExists))
}

func TestBuildNarrowsToTheSelectedItems(t *testing.T) {
	a := Answers{
		Languages: []config.Language{langAlpha, langBeta},
		Items:     []config.ItemID{config.ItemConditionalBranch, config.ItemFunctionArgument, config.ItemLocalVariable},
	}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: one(),
		config.ItemFunctionArgument:  {Points: 1, AppliesTo: config.SideProduction},
		config.ItemLocalVariable:     one(),
	}, cfg.Items[langAlpha][0].Items, "the default setting, or 1 point on both sides")
	assert.Equal(t, map[config.ItemID]config.ItemSetting{config.ItemConditionalBranch: one()},
		cfg.Items[langBeta][0].Items, "an item beta does not support is dropped")
}

func TestBuildItemsByLanguage(t *testing.T) {
	a := alphaAnswers()
	a.Languages = append(a.Languages, langBeta)
	a.ItemsByLanguage = map[config.Language][]config.ItemID{langBeta: {config.ItemInheritance}}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, alphaSpec().Defaults.Items, cfg.Items[langAlpha][0].Items)
	assert.Equal(t, map[config.ItemID]config.ItemSetting{config.ItemInheritance: one()}, cfg.Items[langBeta][0].Items)
}

func TestSeedItems(t *testing.T) {
	assert.Equal(t, []config.ItemID{
		config.ItemConditionalBranch, config.ItemErrorCheck, config.ItemLoop,
		config.ItemContextualCoupling, config.ItemFunctionArgument,
	}, SeedItems(Answers{}, alphaSpec()), "the defaults, in the language order")
	assert.Equal(t, []config.ItemID{config.ItemLoop},
		SeedItems(Answers{Items: []config.ItemID{config.ItemSwitchCase, config.ItemLoop}}, alphaSpec()))
}

func TestBuildPointsOverride(t *testing.T) {
	a := alphaAnswers()
	a.Points = map[config.ItemID]int{config.ItemFunctionArgument: 0}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	items := cfg.Items[langAlpha][0].Items
	assert.Equal(t, config.ItemSetting{Points: 0, AppliesTo: config.SideProduction}, items[config.ItemFunctionArgument])
	assert.Equal(t, one(), items[config.ItemLoop])
}

func TestBuildMixedProjectsScopeTheGlobsOfSomeLanguagesToTheirFiles(t *testing.T) {
	a := Answers{Languages: []config.Language{langGamma, langBeta, langAlpha}, DefaultExcludes: true}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, []string{
		"**/vendor/**/*.alpha",
		"**/build/**/*.beta", "**/build/**/*.gamma",
		"**/target/**/*.beta", "**/target/**/*.gamma",
	}, cfg.Exclude, "specs order, once per extension of the languages that list each glob")
	assert.Equal(t, []string{"**/*_test.alpha", "**/src/test/**/*.beta", "**/src/test/**/*.gamma"}, cfg.Tests,
		"a glob that already ends in an extension of its language is kept")
	assert.Equal(t, config.UnitFile, cfg.Units[langBeta])
	assert.Equal(t, config.UnitType, cfg.Units[langAlpha])
}

func TestBuildMixedProjectsKeepTheGlobsEveryLanguageLists(t *testing.T) {
	a := Answers{Languages: []config.Language{langGamma, langBeta}, DefaultExcludes: true}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, []string{"**/build/**", "**/target/**"}, cfg.Exclude, "without duplicates")
	assert.Equal(t, []string{"**/src/test/**"}, cfg.Tests)
}

func TestWithExtensionNarrowsAGlobToOneExtension(t *testing.T) {
	assert.Equal(t, "**/src/test/**/*.java", withExtension("**/src/test/**", ".java"))
	assert.Equal(t, "**/*_gen.go", withExtension("**/*_gen", ".go"))
}

func TestEndsInOneOfIgnoresCase(t *testing.T) {
	assert.True(t, endsInOneOf("**/*.D.TS", []string{".tsx", ".ts"}))
	assert.False(t, endsInOneOf("**/src/test/**", []string{".java"}))
}

func TestBuildWithoutDefaultExcludes(t *testing.T) {
	a := alphaAnswers()
	a.DefaultExcludes = false
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Empty(t, cfg.Exclude)
	assert.NotEmpty(t, cfg.Tests, "tests are not excludes")
}

func TestBuildPackagesPassthrough(t *testing.T) {
	a := alphaAnswers()
	a.Packages = []string{" com.acme ", "", "com.acme", "org.other"}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, []string{"com.acme", "org.other"}, cfg.InternalCoupling.Packages)
}

func TestBuildPackagesByLanguage(t *testing.T) {
	a := Answers{
		Languages: []config.Language{langBeta, langAlpha},
		Packages:  []string{"shared.prefix"},
		PackagesByLanguage: map[config.Language][]string{
			langAlpha: {"github.com/acme/api", "shared.prefix"},
			langBeta:  {"com.acme.app"},
			langGamma: {"dropped"},
		},
	}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, []string{"shared.prefix", "github.com/acme/api", "com.acme.app"},
		cfg.InternalCoupling.Packages, "specs order, not selection order; unselected languages dropped")
}

func TestSeedPackages(t *testing.T) {
	byLang := Answers{
		Packages:           []string{"flag.prefix"},
		PackagesByLanguage: map[config.Language][]string{langAlpha: {"github.com/acme/api"}},
	}
	assert.Equal(t, []string{"github.com/acme/api"}, SeedPackages(byLang, langAlpha))
	assert.Empty(t, SeedPackages(byLang, langBeta))
	assert.Equal(t, []string{"flag.prefix"}, SeedPackages(Answers{Packages: []string{"flag.prefix"}}, langAlpha))
}

func TestBuildDuplicateLanguagesAreDropped(t *testing.T) {
	a := alphaAnswers()
	a.Languages = []config.Language{langAlpha, langAlpha}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Len(t, cfg.Items, 1)
}

func TestBuildCustomTimeout(t *testing.T) {
	a := alphaAnswers()
	a.Timeout = 30 * time.Second
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	assert.Equal(t, 30*time.Second, cfg.Timeout)
}

func TestBuildUnknownLanguageNamesTheKnownIDs(t *testing.T) {
	_, _, err := Build(Answers{Languages: []config.Language{"rust"}}, testSpecs())
	assert.ErrorContains(t, err, `language "rust" is not one of alpha, beta, gamma`)
}

func TestBuildResultValidates(t *testing.T) {
	a := Answers{
		Languages:   []config.Language{langBeta, langGamma},
		ProjectType: config.ProjectLegacy,
		LegacyMode:  config.ModeMeasureOnly,
		Packages:    []string{"com.acme"},
	}
	cfg, _, err := Build(a, testSpecs())
	require.NoError(t, err)
	issues := config.Validate(cfg, testSpecs())
	assert.False(t, issues.HasErrors(), "issues: %v", issues)
}
