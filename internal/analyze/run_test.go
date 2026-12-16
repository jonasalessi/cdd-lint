package analyze

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// run is the common call: analyze root with cfg and the given languages.
func run(t *testing.T, root string, cfg *config.Config, langs ...*fakeLanguage) (RunResult, error) {
	t.Helper()
	registry := make([]Language, len(langs))
	for i, l := range langs {
		registry[i] = l.language()
	}
	return Run(t.Context(), Request{Root: root, Config: cfg, Languages: registry})
}

func TestRunAnalyzesOnlyTheConfiguredLanguages(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/a.alpha":   "a",
		"src/b.beta":    "b",
		"src/c.unknown": "c",
		"README.md":     "docs",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	beta := &fakeLanguage{id: langBeta, ext: ".beta", result: oneUnit("B", nil)}

	callStart := time.Now()
	got, err := run(t, root, testConfig(langAlpha), alpha, beta)
	callElapsed := time.Since(callStart)

	require.NoError(t, err)
	assert.Equal(t, root, got.Root)
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
	assert.Equal(t, langAlpha, got.Files[0].Language)
	assert.Empty(t, beta.paths(), "beta is registered but not configured")
	assert.False(t, got.Partial)
	// A coarse clock, as on Windows, can measure a fast run as zero.
	assert.GreaterOrEqual(t, got.Elapsed, time.Duration(0))
	assert.LessOrEqual(t, got.Elapsed, callElapsed, "elapsed is the wall-clock time of the run")
}

func TestRunMatchesExtensionsCaseInsensitively(t *testing.T) {
	root := writeTree(t, map[string]string{"src/A.ALPHA": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/A.ALPHA"}, paths(got.Files))
}

func TestRunSkipsDependencyAndBuildDirectories(t *testing.T) {
	root := writeTree(t, map[string]string{
		"package.json":                    "{}",
		"src/a.alpha":                     "a",
		"node_modules/dep/b.alpha":        "b",
		"vendor/c.alpha":                  "c",
		"build/d.alpha":                   "d",
		"dist/e.alpha":                    "e",
		"target/f.alpha":                  "f",
		"out/g.alpha":                     "g",
		".git/objects/h.alpha":            "h",
		"src/nested/node_modules/i.alpha": "i",
		"third_party/j.alpha":             "j",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
	assert.Equal(t, []string{"src/a.alpha"}, alpha.paths(), "a skipped directory is not part of the project")
}

func TestRunEntersABuildDirectoryWithoutAManifestBesideIt(t *testing.T) {
	root := writeTree(t, map[string]string{
		"internal/build/a.alpha":   "a",
		"com/acme/target/b.alpha":  "b",
		"app/pom.xml":              "<project/>",
		"app/target/c.alpha":       "c",
		"app/src/out/d.alpha":      "d",
		"web/package.json":         "{}",
		"web/dist/e.alpha":         "e",
		"web/src/dist/f.alpha":     "f",
		"gradle/build.gradle.kts":  "",
		"gradle/build/g.alpha":     "g",
		"settings/settings.gradle": "",
		"settings/out/h.alpha":     "h",
		"ant/build.xml":            "<project/>",
		"ant/build/i.alpha":        "i",
		"kts/settings.gradle.kts":  "",
		"kts/target/j.alpha":       "j",
		"groovy/build.gradle":      "",
		"groovy/dist/k.alpha":      "k",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"app/src/out/d.alpha", "com/acme/target/b.alpha", "internal/build/a.alpha", "web/src/dist/f.alpha",
	}, paths(got.Files), "only the build output beside a manifest is skipped")
}

func TestRunExcludeWinsOverInclude(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/order.alpha":      "a",
		"src/order.test.alpha": "b",
		"lib/order.alpha":      "c",
	})
	cfg := testConfig(langAlpha)
	cfg.Include = []string{"src/**"}
	cfg.Exclude = []string{"**/*.test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/order.alpha"}, paths(got.Files))
}

func TestRunResolvesItemsAndLimitsPerFile(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/app/order.alpha": "a",
		"src/dto/order.alpha": "b",
	})
	cfg := testConfig(langAlpha)
	cfg.Items[langAlpha] = append(cfg.Items[langAlpha], config.PatternItem{
		Pattern: ".*/dto/.*",
		Items:   map[config.ItemID]config.ItemSetting{config.ItemFrameworkCoupling: points(0)},
	})
	cfg.ICPLimits[langAlpha] = append(cfg.ICPLimits[langAlpha], config.PatternLimit{
		Pattern: ".*/dto/.*",
		Limit:   20,
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("Order", map[config.ItemID]int{
		config.ItemConditionalBranch: 3,
		config.ItemFrameworkCoupling: 4,
	})}

	got, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	require.Len(t, got.Files, 2)

	app := got.Files[0].Units[0]
	assert.Equal(t, "src/app/order.alpha", got.Files[0].Path)
	assert.Equal(t, 11, app.Total, "3 branches plus 4 framework types at 2")
	assert.Equal(t, 10, app.Limit)
	assert.Equal(t, StatusViolation, app.Status)

	dto := got.Files[1].Units[0]
	assert.Equal(t, "src/dto/order.alpha", got.Files[1].Path)
	assert.Equal(t, 3, dto.Total, "the dto pattern merges framework_coupling at 0 over the default")
	assert.Equal(t, 20, dto.Limit)
	assert.Equal(t, StatusOK, dto.Status)
	assert.Contains(t, dto.Items, ItemScore{Item: config.ItemFrameworkCoupling, Count: 4, Points: 0, Subtotal: 0},
		"an item at 0 points stays in the breakdown")

	assert.Equal(t, 1, got.Violations())
	assert.Equal(t, 2, got.UnitCount())
}

func TestRunDropsItemsThatAreNotConfigured(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", map[config.ItemID]int{
		config.ItemConditionalBranch: 2,
		config.ItemFunctionArgument:  9,
	})}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	unit := got.Files[0].Units[0]
	for _, i := range unit.Items {
		assert.NotEqual(t, config.ItemFunctionArgument, i.Item, "function_argument is not configured")
	}
	for _, o := range unit.Occurrences {
		assert.NotEqual(t, config.ItemFunctionArgument, o.Item)
	}
	assert.Equal(t, 2, unit.Total)
}

func TestRunCarriesAnalyzerWarnings(t *testing.T) {
	warning := "broken.alpha:1:1: syntax error"
	tests := map[string]*fakeLanguage{
		"from Collect": {id: langAlpha, ext: ".alpha", facts: map[string]Facts{
			"broken.alpha": {Warnings: []string{warning}},
		}},
		"from Resolve": {id: langAlpha, ext: ".alpha", result: FileResult{Warnings: []string{warning}}},
	}
	for name, alpha := range tests {
		t.Run(name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"broken.alpha": "a"})

			got, err := run(t, root, testConfig(langAlpha), alpha)

			require.NoError(t, err)
			require.Len(t, got.Files, 1)
			assert.Equal(t, []string{warning}, got.Files[0].Warnings)
			assert.Empty(t, got.Files[0].Units, "a skipped file contributes no units")
			assert.Empty(t, got.Warnings, "a file warning is not a run warning")
		})
	}
}

func TestRunListsTheUnitsOfAFileInSourceOrder(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: FileResult{Units: []Unit{
		{Name: "Last", Kind: kindClass, Line: 9, Col: 1},
		{Name: "Right", Kind: kindClass, Line: 2, Col: 8},
		{Name: "Left", Kind: kindClass, Line: 2, Col: 1},
	}}}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	require.Len(t, got.Files, 1)
	var names []string
	for _, u := range got.Files[0].Units {
		names = append(names, u.Name)
	}
	assert.Equal(t, []string{"Left", "Right", "Last"}, names, "by line, then by column")
}

func TestRunClosesOneAnalyzerPerWorkerAndLanguage(t *testing.T) {
	files := map[string]string{}
	for i := range 40 {
		files[filepath.Join("src", string(rune('a'+i%20))+string(rune('a'+i/20))+".alpha")] = "x"
	}
	root := writeTree(t, files)
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Len(t, got.Files, len(files))
	built := alpha.instances()
	assert.NotEmpty(t, built)
	assert.Equal(t, int64(len(built)), alpha.closes.Load(), "every analyzer is closed exactly once")
}

func TestRunAbortsWhenAnAnalyzerFailsToRelease(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil),
		resolveCloseErr: errors.New("parser leaked")}

	_, err := run(t, root, testConfig(langAlpha), alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parser leaked")
}

func TestRunReportsFilesInPathOrder(t *testing.T) {
	root := writeTree(t, map[string]string{
		"z.alpha":       "z",
		"a/b.alpha":     "b",
		"a.alpha":       "a",
		"a/a/c.alpha":   "c",
		"m/n/o/d.alpha": "d",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"a.alpha", "a/a/c.alpha", "a/b.alpha", "m/n/o/d.alpha", "z.alpha"}, paths(got.Files))
}

func TestRunRejectsAMissingConfiguration(t *testing.T) {
	_, err := Run(t.Context(), Request{Root: t.TempDir()})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no configuration")
}

func TestRunRejectsAnInvalidPattern(t *testing.T) {
	tests := map[string]struct {
		breakConfig func(cfg *config.Config)
		wantErr     string
	}{
		"exclude": {
			func(cfg *config.Config) { cfg.Exclude = []string{"regex:("} },
			"exclude: invalid regex",
		},
		"tests": {
			func(cfg *config.Config) { cfg.Tests = []string{"regex:("} },
			"tests: invalid regex",
		},
		"items": {
			func(cfg *config.Config) { cfg.Items[langAlpha] = config.PatternItems{{Pattern: "("}} },
			"items.alpha",
		},
		"icp-limits": {
			func(cfg *config.Config) { cfg.ICPLimits[langAlpha] = config.PatternLimits{{Pattern: "("}} },
			"icp-limits.alpha",
		},
		"test-icp-limits": {
			func(cfg *config.Config) {
				cfg.TestICPLimits = map[config.Language]config.PatternLimits{langAlpha: {{Pattern: "("}}}
			},
			"test-icp-limits.alpha",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig(langAlpha)
			tt.breakConfig(cfg)
			alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}
			root := writeTree(t, map[string]string{"a.alpha": "a"})

			_, err := run(t, root, cfg, alpha)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestRunReportsAMissingRoot(t *testing.T) {
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := run(t, filepath.Join(t.TempDir(), "absent"), testConfig(langAlpha), alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "walk ")
}

func TestRunReportsAnUnreadableFile(t *testing.T) {
	root := writeTree(t, map[string]string{"secret.alpha": "a"})
	require.NoError(t, os.Chmod(filepath.Join(root, "secret.alpha"), 0o000))
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "secret.alpha"), 0o644) })
	if _, err := os.ReadFile(filepath.Join(root, "secret.alpha")); err == nil {
		t.Skip("the test user reads any file")
	}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	_, err := run(t, root, testConfig(langAlpha), alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "analyze secret.alpha")
}

func TestRunAbortsOnAnAnalyzerError(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", err: errors.New("parser exploded")}

	_, err := run(t, root, testConfig(langAlpha), alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "analyze a.alpha: parser exploded")
}

func TestRunOnAnEmptyTree(t *testing.T) {
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	got, err := run(t, t.TempDir(), testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Empty(t, got.Files)
	assert.Empty(t, alpha.instances(), "no file, no analyzer")
	assert.Zero(t, got.Violations())
	assert.Zero(t, got.UnitCount())
}

func TestRunAnalyzesSeveralLanguagesTogether(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.beta": "b"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	beta := &fakeLanguage{
		id:     langBeta,
		ext:    ".beta",
		result: FileResult{Units: []Unit{{Name: "b.beta", Kind: UnitKindFile}}},
	}

	got, err := run(t, root, testConfig(langAlpha, langBeta), alpha, beta)

	require.NoError(t, err)
	assert.Equal(t, []string{"a.alpha", "b.beta"}, paths(got.Files))
	assert.Equal(t, langBeta, got.Files[1].Language)
	assert.Equal(t, UnitKindFile, got.Files[1].Units[0].Kind)
}
