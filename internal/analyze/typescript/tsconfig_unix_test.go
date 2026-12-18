//go:build unix

package typescript

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

func TestTSConfigThatIsANamedPipeIsAnError(t *testing.T) {
	dir := t.TempDir()
	testenv.Fifo(t, filepath.Join(dir, tsconfigName))
	_, err := readTSConfig(dir)
	require.ErrorIs(t, err, regularfile.ErrNotRegular)
}

func TestTSConfigExtendsOfANamedPipeAddsNothing(t *testing.T) {
	dir := t.TempDir()
	testenv.Fifo(t, filepath.Join(dir, "base.json"))
	write(t, dir, tsconfigName, `{"extends": "./base.json", "compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`)
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
}

func TestTSConfigCountsSymlinksToOneFileOnce(t *testing.T) {
	dir := t.TempDir()
	files := extendsChain(maxDocuments - 1)
	files["pad.json"] = `{}`
	files[tsconfigName] = `{"extends": ["./a.json", "./b.json", "./pad.json", "./c1.json"]}`
	for rel, content := range files {
		write(t, dir, rel, content)
	}
	for _, link := range []string{"a.json", "b.json"} {
		require.NoError(t, os.Symlink("pad.json", filepath.Join(dir, link)))
	}
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"@far/"}, cfg.aliasPrefixes(), "a.json, b.json and pad.json are one file")
}

func TestTSConfigReferencesThroughSymlinksYieldOneSettingsValue(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.json", `{"compilerOptions": {"paths": {"@lib/*": ["lib/*"]}}}`)
	for _, link := range []string{"a.json", "b.json"} {
		require.NoError(t, os.Symlink("lib.json", filepath.Join(dir, link)))
	}
	refs := []projectReference{{Path: "./a.json"}, {Path: "./b.json"}, {Path: "./lib.json"}}
	doc := tsconfigDocument{References: refs}
	got := newChainReader().referenced(doc, dir)
	assert.Len(t, got, 1, "a.json, b.json and lib.json are one file")
}
