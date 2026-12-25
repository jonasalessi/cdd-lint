package analyze

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// unmeasuredFiles are one measured file, one file that exclude matches and
// one that include leaves out.
var unmeasuredFiles = map[string]string{"src/a.alpha": "a", "src/dto/b.alpha": "b", "lib/c.alpha": "c"}

// unmeasuredConfig keeps src/ and drops src/dto/.
func unmeasuredConfig() *config.Config {
	cfg := testConfig(langAlpha)
	cfg.Include = []string{"src/**"}
	cfg.Exclude = []string{"**/dto/**"}
	return cfg
}

// unmeasuredLanguage declares a type in every file, and gives the files
// the run does not measure a unit, a sighting, a doubt and a warning that
// must never show.
func unmeasuredLanguage() *fakeLanguage {
	noisy := FileResult{
		Units:     []Unit{unitWith("Noise", map[config.ItemID]int{config.ItemConditionalBranch: 1})},
		Sightings: []Sighting{{Construct: config.ConstructDecorator, Line: 1}},
		Doubts:    []Doubt{{Construct: config.ConstructDecorator, Question: "?", Line: 1}},
		Warnings:  []string{"noise"},
	}
	return &fakeLanguage{
		id:  langAlpha,
		ext: ".alpha",
		facts: map[string]Facts{
			"src/a.alpha":     {Declarations: []Declaration{{Scope: "p", Name: "A", Kind: DeclType}}},
			"src/dto/b.alpha": declaresWithWarning("Dto"),
			"lib/c.alpha":     declaresWithWarning("Lib"),
		},
		results: map[string]FileResult{
			"src/a.alpha":     oneUnit("A", nil),
			"src/dto/b.alpha": noisy,
			"lib/c.alpha":     noisy,
		},
	}
}

// declaresWithWarning declares the type name in package p with a syntax
// warning.
func declaresWithWarning(name string) Facts {
	return Facts{
		Declarations: []Declaration{{Scope: "p", Name: name, Kind: DeclType}},
		MemberOwners: []UnitKey{{Scope: "p", Name: "A"}},
		Warnings:     []string{"syntax error at 1:1"},
	}
}

func TestRunPutsTheFilesItDoesNotMeasureInTheProjectTable(t *testing.T) {
	for name, named := range map[string][]string{"full run": nil, "narrowed run": {"src/a.alpha"}} {
		t.Run(name, func(t *testing.T) {
			root := writeTree(t, unmeasuredFiles)
			alpha := unmeasuredLanguage()

			got, err := runPaths(t, root, unmeasuredConfig(), named, alpha)

			require.NoError(t, err)
			table := alpha.contexts[0].Table
			assert.Len(t, table.Lookup("p", "Dto"), 1, "exclude matches it")
			assert.Len(t, table.Lookup("p", "Lib"), 1, "include leaves it out")
			assert.Equal(t, []string{"src/a.alpha"}, alpha.fullPaths(),
				"read for their declarations only, even when they hold a member of a unit in scope")
			assert.Equal(t, []string{"lib/c.alpha", "src/a.alpha", "src/dto/b.alpha"}, alpha.paths())
			assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files), "no unit and no warning")
			assert.Empty(t, got.Uncovered, "no sighting and no doubt")
		})
	}
}

func TestRunSkipsAFileItDoesNotMeasureWhenItCannotBeCollected(t *testing.T) {
	root := writeTree(t, unmeasuredFiles)
	alpha := unmeasuredLanguage()
	alpha.errs = map[string]error{"lib/c.alpha": errors.New("parser exploded")}
	require.NoError(t, os.Chmod(filepath.Join(root, "src", "dto", "b.alpha"), 0o000))
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "src", "dto", "b.alpha"), 0o644) })

	got, err := run(t, root, unmeasuredConfig(), alpha)

	require.NoError(t, err, "a file the run does not measure never fails it")
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
	assert.Empty(t, alpha.contexts[0].Table.Lookup("p", "Lib"))
}

func TestFirstRoundQueuesTheFilesItDoesNotMeasureLast(t *testing.T) {
	f := found{
		all: []candidate{
			{path: "a.alpha", lang: langAlpha},
			{path: "b.alpha", lang: langAlpha, measured: true},
			{path: "c.alpha", lang: langAlpha, measured: true},
		},
		scope:    map[string]bool{"c.alpha": true},
		narrowed: true,
	}

	jobs := firstRound(f, map[config.Language]bool{langAlpha: true})

	require.Len(t, jobs, 3)
	assert.Equal(t, []string{"c.alpha", "b.alpha", "a.alpha"}, []string{jobs[0].path, jobs[1].path, jobs[2].path})
	assert.True(t, jobs[0].full)
	assert.False(t, jobs[2].full)
}

type fakeSkipperAnalyzer struct {
	*fakeAnalyzer
	skip func(path string, head []byte) bool
}

func (a *fakeSkipperAnalyzer) SkipOversized(path string, head []byte) bool {
	return a.skip(path, head)
}

func skipperLanguage(f *fakeLanguage, skip func(path string, head []byte) bool) Language {
	lang := f.language()
	base := lang.NewAnalyzer
	lang.NewAnalyzer = func(opts Options) Analyzer {
		return &fakeSkipperAnalyzer{fakeAnalyzer: base(opts).(*fakeAnalyzer), skip: skip}
	}
	return lang
}

func writeOversizedFile(t *testing.T, root, rel, prefix string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(prefix), 0o644))
	require.NoError(t, os.Truncate(full, regularfile.MaxSize+1))
}

func TestRunSkipsOversizedFileWhenAnalyzerRecognizesIt(t *testing.T) {
	cases := map[string][]string{
		"full run":         nil,
		"narrowed sibling": {"src/a.alpha"},
		"narrowed skipped": {"src/big.alpha"},
	}
	for name, named := range cases {
		t.Run(name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"src/a.alpha": "a"})
			writeOversizedFile(t, root, "src/big.alpha", "// GENERATED\n")
			alpha := &fakeLanguage{
				id:      langAlpha,
				ext:     ".alpha",
				results: map[string]FileResult{"src/a.alpha": oneUnit("A", nil)},
			}
			lang := skipperLanguage(alpha, func(path string, head []byte) bool {
				return path == "src/big.alpha" && bytes.HasPrefix(head, []byte("// GENERATED\n"))
			})

			got, err := Run(t.Context(), Request{
				Root: root, Config: testConfig(langAlpha), Languages: []Language{lang}, Paths: named,
			})

			require.NoError(t, err)
			assert.False(t, got.Partial)
			assert.Empty(t, got.Warnings)
			if name == "narrowed skipped" {
				assert.Empty(t, got.Files)
			} else {
				assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
			}
		})
	}
}

func TestRunFailsOnOversizedFileWhenSkipperRejectsIt(t *testing.T) {
	root := writeTree(t, map[string]string{"src/a.alpha": "a"})
	writeOversizedFile(t, root, "src/big.alpha", "regular source\n")
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	lang := skipperLanguage(alpha, func(string, []byte) bool { return false })

	_, err := Run(t.Context(), Request{
		Root: root, Config: testConfig(langAlpha), Languages: []Language{lang},
	})

	require.ErrorIs(t, err, regularfile.ErrTooLarge)
}

func TestRunFailsOnOversizedFileWithoutSkipper(t *testing.T) {
	root := writeTree(t, map[string]string{"src/a.alpha": "a"})
	writeOversizedFile(t, root, "src/big.alpha", "// GENERATED\n")
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	_, err := run(t, root, testConfig(langAlpha), alpha)

	require.ErrorIs(t, err, regularfile.ErrTooLarge)
}

func TestSkipOversizedFailsClosedWhenPrefixReadFails(t *testing.T) {
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	lang := skipperLanguage(alpha, func(string, []byte) bool { return true })
	a := lang.NewAnalyzer(Options{})
	job := collectJob{path: "missing.alpha", lang: langAlpha, measured: true}
	assert.False(t, job.skipOversized(a, t.TempDir(), regularfile.ErrTooLarge))
}
