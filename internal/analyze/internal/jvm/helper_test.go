package jvm_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/java"
	"github.com/jonasalessi/cdd-lint/internal/analyze/kotlin"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The tests of this file's package run the Java and Kotlin analyzers, the
// two users of the shared JVM resolution, on small sources: alone when the
// rule needs no project table, or through the pipeline when it does.

// projectPrefix is the package prefix of every test project.
const projectPrefix = "com.acme"

// jvmLanguages are the languages that share the JVM resolution.
var jvmLanguages = []analyze.Language{
	{Spec: java.Spec(), NewAnalyzer: java.NewAnalyzer},
	{Spec: kotlin.Spec(), NewAnalyzer: kotlin.NewAnalyzer},
}

// javaLanguage and kotlinLanguage name the entries of jvmLanguages.
var javaLanguage, kotlinLanguage = jvmLanguages[0], jvmLanguages[1]

// option edits the configuration of one pipeline run.
type option func(*config.Config)

// measureProject lays out files and runs the pipeline over them with Java
// and Kotlin at every item 1 point and one unit per type.
func measureProject(t *testing.T, files map[string]string, opts ...option) analyze.RunResult {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	}
	cfg := projectConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	res, err := analyze.Run(t.Context(), analyze.Request{Root: root, Config: cfg, Languages: jvmLanguages})
	require.NoError(t, err)
	return res
}

// projectConfig is the configuration every pipeline run starts from.
func projectConfig() *config.Config {
	cfg := &config.Config{
		Version:          config.SchemaVersion,
		ProjectType:      config.ProjectGreenfield,
		Units:            map[config.Language]config.UnitMode{},
		Items:            map[config.Language]config.PatternItems{},
		ICPLimits:        map[config.Language]config.PatternLimits{},
		Enforcement:      config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
		Timeout:          time.Minute,
		Reporter:         config.Reporter{Format: config.FormatConsole},
		InternalCoupling: config.InternalCoupling{Packages: []string{projectPrefix}},
	}
	for _, lang := range jvmLanguages {
		configure(cfg, lang.Spec)
	}
	return cfg
}

// configure adds spec's language to cfg with every item at 1 point.
func configure(cfg *config.Config, spec config.LanguageSpec) {
	items := map[config.ItemID]config.ItemSetting{}
	for _, id := range spec.Items {
		items[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	cfg.Units[spec.ID] = config.UnitType
	cfg.Items[spec.ID] = config.PatternItems{{Pattern: config.PatternAll, Items: items}}
	cfg.ICPLimits[spec.ID] = config.PatternLimits{{Pattern: config.PatternAll, Limit: 100}}
}

// withoutItem leaves one item out of both languages, so the constructs it
// covers are listed as uncovered.
func withoutItem(id config.ItemID) option {
	return func(cfg *config.Config) {
		for _, lang := range jvmLanguages {
			delete(cfg.Items[lang.Spec.ID][0].Items, id)
		}
	}
}

// unitNamed returns the reported unit with the given name, failing when it
// is absent.
func unitNamed(t *testing.T, res analyze.RunResult, name string) analyze.UnitReport {
	t.Helper()
	for _, f := range res.Files {
		for _, u := range f.Units {
			if u.Name == name {
				return u
			}
		}
	}
	t.Fatalf("no unit named %q in %+v", name, res.Files)
	return analyze.UnitReport{}
}

// keysOf returns the keys of the occurrences of item in u, in source order.
func keysOf(u analyze.UnitReport, item config.ItemID) []string {
	var out []string
	for _, o := range u.Occurrences {
		if o.Item == item {
			out = append(out, o.Key)
		}
	}
	return out
}

// countOf sums the occurrences of item in u.
func countOf(u analyze.UnitReport, item config.ItemID) int {
	n := 0
	for _, o := range u.Occurrences {
		if o.Item == item {
			n += o.Count
		}
	}
	return n
}

// uncovered returns how many times lang's construct was listed as
// uncovered.
func uncovered(res analyze.RunResult, lang analyze.Language, construct config.ConstructID) int {
	for _, u := range res.Uncovered {
		if u.Language == lang.Spec.ID && u.Construct == construct {
			return u.Count
		}
	}
	return 0
}

// resolveSource collects and resolves one source of lang alone, with no
// project table and one unit per type.
func resolveSource(t *testing.T, lang analyze.Language, src string) analyze.FileResult {
	t.Helper()
	a := lang.NewAnalyzer(analyze.Options{InternalPrefixes: []string{projectPrefix}})
	closer, ok := a.(io.Closer)
	require.True(t, ok, "the analyzer must implement io.Closer")
	t.Cleanup(func() { require.NoError(t, closer.Close()) })
	in := analyze.CollectInput{Path: inlinePath(lang), Src: []byte(src), Full: true}
	facts, err := a.Collect(t.Context(), in)
	require.NoError(t, err)
	require.Empty(t, facts.Warnings, "inline source must parse:\n%s", src)
	res, err := a.Resolve(t.Context(), facts, analyze.ResolveContext{Mode: config.UnitType})
	require.NoError(t, err)
	return res
}

// inlinePath is the file name an inline source of lang is read as.
func inlinePath(lang analyze.Language) string {
	return "src/Inline" + lang.Spec.Extensions[0]
}
