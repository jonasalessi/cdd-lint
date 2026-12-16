package analyze

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestRunFeedsInternalPrefixesToEveryAnalyzer(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.InternalCoupling = config.InternalCoupling{AutoDetect: true, Packages: []string{"@app/", "com.acme"}}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	entry := alpha.language()
	entry.Spec.DetectPackages = func(ctx context.Context, dir string) ([]string, error) {
		assert.NoError(t, ctx.Err())
		assert.Equal(t, root, dir, "detection runs against the run root")
		return []string{"@lib/", "@app/"}, nil
	}

	_, err := Run(t.Context(), Request{Root: root, Config: cfg, Languages: []Language{entry}})

	require.NoError(t, err)
	built := alpha.instances()
	require.NotEmpty(t, built)
	for _, a := range built {
		assert.Equal(t, []string{"@app/", "@lib/", "com.acme"}, a.opts.InternalPrefixes,
			"configured and detected prefixes, sorted and deduplicated")
		assert.True(t, filepath.IsAbs(a.opts.Root), "the analyzer gets the absolute root")
	}
}

func TestRunCallsNewRunOnceAndBuildsEveryAnalyzerWithWhatItReturns(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b", "c.alpha": "c"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	entry := alpha.language()
	var runs []Options
	var fromRun atomic.Int64
	entry.NewRun = func(opts Options) func(Options) Analyzer {
		runs = append(runs, opts)
		return func(opts Options) Analyzer {
			fromRun.Add(1)
			return alpha.newAnalyzer(opts)
		}
	}

	_, err := Run(t.Context(), Request{Root: root, Config: testConfig(langAlpha), Languages: []Language{entry}})

	require.NoError(t, err)
	require.Len(t, runs, 1)
	assert.Equal(t, root, runs[0].Root, "NewRun gets the run root")
	assert.Equal(t, int64(len(alpha.instances())), fromRun.Load(), "every worker builds through NewRun")
}

func TestRunIgnoresDetectionWhenAutoDetectIsOff(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.InternalCoupling = config.InternalCoupling{Packages: []string{"com.acme"}}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	entry := alpha.language()
	entry.Spec.DetectPackages = func(context.Context, string) ([]string, error) {
		t.Error("detection must not run when auto_detect is off")
		return nil, nil
	}

	_, err := Run(t.Context(), Request{Root: root, Config: cfg, Languages: []Language{entry}})

	require.NoError(t, err)
	assert.Equal(t, []string{"com.acme"}, alpha.instances()[0].opts.InternalPrefixes)
}

func TestRunReportsAFailingPackageDetection(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.InternalCoupling = config.InternalCoupling{AutoDetect: true}
	entry := (&fakeLanguage{id: langAlpha, ext: ".alpha"}).language()
	entry.Spec.DetectPackages = func(context.Context, string) ([]string, error) {
		return nil, errors.New("no manifest")
	}

	_, err := Run(t.Context(), Request{Root: root, Config: cfg, Languages: []Language{entry}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "detect alpha packages")
}

func TestRunRejectsSelectedUnavailableLanguage(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	entry := Language{Spec: config.LanguageSpec{ID: langAlpha, Extensions: []string{".alpha"}}}

	_, err := Run(t.Context(), Request{Root: root, Config: testConfig(langAlpha), Languages: []Language{entry}})

	require.Error(t, err)
	assert.Equal(t, "no analyzer for alpha yet", err.Error())
}

func TestRunAllowsUnselectedUnavailableLanguage(t *testing.T) {
	entry := Language{Spec: config.LanguageSpec{ID: langAlpha, Extensions: []string{".alpha"}}}

	got, err := Run(t.Context(), Request{
		Root:      t.TempDir(),
		Config:    testConfig(langAlpha),
		Languages: []Language{entry},
	})

	require.NoError(t, err)
	assert.Empty(t, got.Files)
}

func TestRunMixedConfigurationOnlyInitializesSelectedLanguage(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/a.alpha": "a",
		"src/b.beta":  "b",
	})
	cfg := testConfig(langAlpha, langBeta)
	cfg.InternalCoupling.AutoDetect = true
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	beta := Language{Spec: config.LanguageSpec{
		ID:         langBeta,
		Extensions: []string{".beta"},
		DetectPackages: func(context.Context, string) ([]string, error) {
			t.Error("an unselected language must not detect packages")
			return nil, nil
		},
	}}

	got, err := Run(t.Context(), Request{
		Root:      root,
		Config:    cfg,
		Languages: []Language{alpha.language(), beta},
		Paths:     []string{"src/a.alpha"},
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
}

func TestRunSelectedUnavailableLanguageStopsBeforeAnalysis(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/a.alpha": "a",
		"src/b.beta":  "b",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	beta := Language{Spec: config.LanguageSpec{ID: langBeta, Extensions: []string{".beta"}}}

	_, err := Run(t.Context(), Request{
		Root:      root,
		Config:    testConfig(langAlpha, langBeta),
		Languages: []Language{alpha.language(), beta},
	})

	require.EqualError(t, err, "no analyzer for beta yet")
	assert.Empty(t, alpha.instances(), "no candidate is analyzed before every selected language is available")
}

func TestRunRejectsAnUnknownLanguage(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := run(t, root, testConfig(langAlpha, langBeta), alpha)

	require.Error(t, err)
	assert.Equal(t, "unknown language beta in items", err.Error())
}
