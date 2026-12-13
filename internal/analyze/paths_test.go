package analyze

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// runPaths is run narrowed to the given root-relative paths.
func runPaths(
	t *testing.T,
	root string,
	cfg *config.Config,
	paths []string,
	langs ...*fakeLanguage,
) (RunResult, error) {
	t.Helper()
	registry := make([]Language, len(langs))
	for i, l := range langs {
		registry[i] = l.language()
	}
	return Run(t.Context(), Request{Root: root, Config: cfg, Languages: registry, Paths: paths})
}

func TestRunPathsNarrowsTheRunToTheNamedFiles(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/a.alpha": "a",
		"src/b.alpha": "b",
		"lib/c.alpha": "c",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"src/b.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/b.alpha"}, paths(got.Files))
}

func TestRunPathsWalksANamedDirectoryAndDeduplicates(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/a.alpha":              "a",
		"src/nested/b.alpha":       "b",
		"src/node_modules/c.alpha": "c",
		"lib/d.alpha":              "d",
	})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"src", "src/a.alpha", "src/a.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha", "src/nested/b.alpha"}, paths(got.Files))
}

func TestRunPathsEntersANamedSkippedDirectory(t *testing.T) {
	root := writeTree(t, map[string]string{"node_modules/dep/a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"node_modules/dep"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"node_modules/dep/a.alpha"}, paths(got.Files), "the caller asked for it")
}

func TestRunPathsRejectsASymlinkedDirectory(t *testing.T) {
	root := writeTree(t, map[string]string{"target/a.alpha": "a"})
	link := filepath.Join(root, "linked")
	if err := os.Symlink(filepath.Join(root, "target"), link); err != nil {
		t.Skipf("cannot create directory symlink: %v", err)
	}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	_, err := runPaths(t, root, testConfig(langAlpha), []string{"linked"}, alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "linked")
	assert.Contains(t, err.Error(), "symlinked directory")
}

func TestRunPathsRejectsAFileNoLanguageClaims(t *testing.T) { // TC-A1
	root := writeTree(t, map[string]string{"README.md": "docs"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := runPaths(t, root, testConfig(langAlpha), []string{"README.md"}, alpha)

	require.EqualError(t, err, "README.md: no configured language claims this file")
}

func TestRunPathsRejectsAnExcludedFile(t *testing.T) {
	root := writeTree(t, map[string]string{"src/a.test.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.Exclude = []string{"**/*.test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := runPaths(t, root, cfg, []string{"src/a.test.alpha"}, alpha)

	require.EqualError(t, err, "src/a.test.alpha is excluded by the configuration")
}

// runPathsSkipping is runPaths with Request.SkipUnclaimed set.
func runPathsSkipping(
	t *testing.T,
	root string,
	cfg *config.Config,
	paths []string,
	langs ...*fakeLanguage,
) (RunResult, error) {
	t.Helper()
	registry := make([]Language, len(langs))
	for i, l := range langs {
		registry[i] = l.language()
	}
	return Run(t.Context(), Request{Root: root, Config: cfg, Languages: registry, Paths: paths, SkipUnclaimed: true})
}

func TestRunSkipUnclaimedDropsAFileNoLanguageClaims(t *testing.T) { // TC-A2
	root := writeTree(t, map[string]string{"README.md": "docs", "src/a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPathsSkipping(t, root, testConfig(langAlpha), []string{"README.md", "src/a.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
}

func TestRunSkipUnclaimedDropsAnExcludedFile(t *testing.T) { // TC-A3
	root := writeTree(t, map[string]string{"src/a.test.alpha": "a", "src/a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.Exclude = []string{"**/*.test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPathsSkipping(t, root, cfg, []string{"src/a.test.alpha", "src/a.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha"}, paths(got.Files))
}

func TestRunSkipUnclaimedStillReportsAMissingPath(t *testing.T) { // TC-A4
	root := writeTree(t, map[string]string{"src/a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := runPathsSkipping(t, root, testConfig(langAlpha), []string{"src/missing.alpha"}, alpha)

	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestRunSkipUnclaimedStillWalksADirectory(t *testing.T) { // TC-A5
	root := writeTree(t, map[string]string{"src/a.alpha": "a", "src/nested/b.alpha": "b", "src/README.md": "docs"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPathsSkipping(t, root, testConfig(langAlpha), []string{"src"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a.alpha", "src/nested/b.alpha"}, paths(got.Files))
}

func TestRunSkipUnclaimedWithNothingEligibleIsEmpty(t *testing.T) { // TC-A6
	root := writeTree(t, map[string]string{"README.md": "docs", "notes.txt": "n"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	got, err := runPathsSkipping(t, root, testConfig(langAlpha), []string{"README.md", "notes.txt"}, alpha)

	require.NoError(t, err)
	assert.Empty(t, got.Files)
}

func TestRunSkipUnclaimedDropsASymlinkedDirectory(t *testing.T) { // TC-A7
	root := writeTree(t, map[string]string{"target/a.alpha": "a", "src/b.alpha": "b"})
	link := filepath.Join(root, "linked")
	if err := os.Symlink(filepath.Join(root, "target"), link); err != nil {
		t.Skipf("cannot create directory symlink: %v", err)
	}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := runPathsSkipping(t, root, testConfig(langAlpha), []string{"linked", "src/b.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/b.alpha"}, paths(got.Files), "git stages the link, not the tree behind it")
}

func TestRunPathsReportsAMissingPath(t *testing.T) {
	root := writeTree(t, map[string]string{"src/a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := runPaths(t, root, testConfig(langAlpha), []string{"src/missing.alpha"}, alpha)

	require.ErrorIs(t, err, os.ErrNotExist)
	_, statErr := os.Lstat(filepath.Join(root, "src", "missing.alpha"))
	var pathErr *fs.PathError
	require.ErrorAs(t, statErr, &pathErr)
	assert.EqualError(t, err, "src/missing.alpha: "+pathErr.Err.Error(), "the path, then the operating system's reason")
}
