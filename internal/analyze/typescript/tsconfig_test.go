package typescript

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

// configOf writes files into a new project and reads its tsconfig.json.
func configOf(t *testing.T, files map[string]string) tsconfig {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		write(t, dir, rel, content)
	}
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	return cfg
}

// candidatesOf is where cfg maps spec, failing when no paths entry does.
func candidatesOf(t *testing.T, cfg tsconfig, spec string) []string {
	t.Helper()
	got, ok := cfg.aliasCandidates(spec)
	require.True(t, ok, "no paths entry matches %q", spec)
	return got
}

func TestTSConfigPathsMapOntoBaseURL(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"tsconfig.json": `{"compilerOptions": {"baseUrl": "web", "paths": {"@app/*": ["src/*"]}}}`,
	})
	assert.Equal(t, []string{"web/src/models/order"}, candidatesOf(t, cfg, "@app/models/order"))
}

func TestTSConfigInheritsPathsRelativeToTheFileThatSetsThem(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"config/base.json": `{"compilerOptions": {"paths": {"@app/*": ["../src/*"]}}}`,
		"tsconfig.json":    `{"extends": "./config/base"}`,
	})
	assert.Equal(t, []string{"src/order"}, candidatesOf(t, cfg, "@app/order"))
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
}

func TestTSConfigInheritedBaseURLIsRelativeToItsFile(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"config/base.json": `{"compilerOptions": {"baseUrl": "../web"}}`,
		"tsconfig.json":    `{"extends": "./config/base.json", "compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`,
	})
	assert.Equal(t, "web", cfg.baseURL)
	assert.Equal(t, []string{"web/src/order"}, candidatesOf(t, cfg, "@app/order"), "baseUrl sets the paths base")
}

func TestTSConfigOwnSettingsWinOverExtendedOnes(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"base.json":     `{"compilerOptions": {"baseUrl": "old", "paths": {"@old/*": ["old/*"]}}}`,
		"tsconfig.json": `{"extends": ["./base.json"], "compilerOptions": {"baseUrl": ".", "paths": {"@app/*": ["src/*"]}}}`,
	})
	assert.Equal(t, ".", cfg.baseURL)
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes(), "paths are replaced, not merged")
}

func TestTSConfigLaterExtendsWin(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"a.json":        `{"compilerOptions": {"paths": {"@a/*": ["a/*"]}}}`,
		"b.json":        `{"compilerOptions": {"paths": {"@b/*": ["b/*"]}}}`,
		"tsconfig.json": `{"extends": ["./a.json", "./b.json"]}`,
	})
	assert.Equal(t, []string{"@b/"}, cfg.aliasPrefixes())
}

func TestTSConfigIgnoresPackageExtendsAndCycles(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"loop.json":     `{"extends": "./tsconfig.json", "compilerOptions": {"paths": {"@loop/*": ["l/*"]}}}`,
		"tsconfig.json": `{"extends": ["@tsconfig/node20/tsconfig.json", "./loop.json"]}`,
	})
	assert.Equal(t, []string{"@loop/"}, cfg.aliasPrefixes())
}

func TestTSConfigReadsThePathsOfReferencedConfigs(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"tsconfig.json":       `{"files": [], "references": [{"path": "./tsconfig.app.json"}, {"path": "./tools"}]}`,
		"tsconfig.app.json":   `{"extends": "./tsconfig.base.json", "compilerOptions": {"paths": {"@/*": ["./src/*"]}}}`,
		"tsconfig.base.json":  `{"compilerOptions": {"baseUrl": "."}}`,
		"tools/tsconfig.json": `{"compilerOptions": {"paths": {"#tools/*": ["./*"]}}}`,
	})
	assert.Equal(t, []string{"src/x"}, candidatesOf(t, cfg, "@/x"))
	assert.Equal(t, []string{"tools/run"}, candidatesOf(t, cfg, "#tools/run"))
	assert.Empty(t, cfg.baseURL, "a referenced baseUrl is not the root's")
}

func TestTSConfigMissingReferenceAddsNothing(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"tsconfig.json": `{"references": [{"path": "./gone.json"}], "compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`,
	})
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
}

func TestTSConfigReadsOnlyRegularFiles(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"base/keep":     "",
		"base.json":     `{"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`,
		"tsconfig.json": `{"extends": "./base"}`,
	})
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes(), "the directory base is not a configuration")
}

func TestTSConfigThatIsADirectoryIsAnError(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, tsconfigName), 0o755))
	_, err := readTSConfig(dir)
	require.ErrorIs(t, err, regularfile.ErrNotRegular)
}

// writePadded writes content into dir/rel, followed by spaces up to size
// bytes, so the file still parses.
func writePadded(t *testing.T, dir, rel, content string, size int) {
	t.Helper()
	write(t, dir, rel, content+strings.Repeat(" ", size-len(content)))
}

// writePastTheCap writes content into dir/rel, padded to one byte past
// regularfile.MaxSize.
func writePastTheCap(t *testing.T, dir, rel, content string) {
	t.Helper()
	writePadded(t, dir, rel, content, regularfile.MaxSize+1)
}

func TestTSConfigOverTheSizeCapIsAnError(t *testing.T) {
	dir := t.TempDir()
	writePastTheCap(t, dir, tsconfigName, tsconfigWithAlias)
	_, err := readTSConfig(dir)
	require.ErrorIs(t, err, regularfile.ErrTooLarge)
}

func TestTSConfigExtendsOverTheSizeCapAddsNothing(t *testing.T) {
	dir := t.TempDir()
	writePastTheCap(t, dir, "base.json", `{"compilerOptions": {"paths": {"@big/*": ["big/*"]}}}`)
	write(t, dir, tsconfigName, `{"extends": ["./base.json", "./base"], "compilerOptions": {"baseUrl": "."}}`)
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	assert.Empty(t, cfg.aliasPrefixes(), "a file past the cap is read like an unreadable one")
	assert.Equal(t, ".", cfg.baseURL)
}

func TestTSConfigRepeatedExtendsWinsAtItsLastPlace(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"a.json":        `{"compilerOptions": {"paths": {"@a/*": ["a/*"]}}}`,
		"b.json":        `{"compilerOptions": {"paths": {"@b/*": ["b/*"]}}}`,
		"tsconfig.json": `{"extends": ["./b.json", "./a.json", "./b.json"]}`,
	})
	assert.Equal(t, []string{"@b/"}, cfg.aliasPrefixes())
}

func TestExtendedNamesListsEachFileOnce(t *testing.T) {
	extends := slices.Repeat([]string{"./a.json", "./x/../b.json", "@tsconfig/node20"}, 10_000)
	extends = append(extends, "./a.json")
	dir := filepath.Join("project", "config")
	assert.Equal(t, []string{filepath.Join(dir, "b.json"), filepath.Join(dir, "a.json")}, extendedNames(extends, dir))
}

func TestTSConfigPathWithoutAStarMatchesOnlyItself(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"tsconfig.json": `{"compilerOptions": {"paths": {"config": ["src/config/index.ts"]}}}`,
	})
	assert.Equal(t, []string{"src/config/index.ts"}, candidatesOf(t, cfg, "config"))
	_, ok := cfg.aliasCandidates("config/extra")
	assert.False(t, ok)
}

func TestTSConfigExtendsThatDoesNotReadAddsNothing(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"broken.json":   "{not json",
		"tsconfig.json": `{"extends": ["./missing", "./broken.json"], "compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`,
	})
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
}

func TestTSConfigSelfExtendingChainEndsQuickly(t *testing.T) {
	self := strings.Repeat(`"./tsconfig.json", `, 6)
	refs := strings.Repeat(`{"path": "./tsconfig.json"}, `, 6)
	dir := t.TempDir()
	write(t, dir, tsconfigName, `{"extends": [`+self+`"./tsconfig"], "references": [`+refs+`{"path": "."}],
		"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`)
	done := make(chan tsconfig, 1)
	go func() {
		cfg, _ := readTSConfig(dir)
		done <- cfg
	}()
	select {
	case cfg := <-done:
		assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
	case <-time.After(5 * time.Second):
		t.Fatal("reading a tsconfig.json that extends and references itself did not end")
	}
}

// extendsChain returns a tsconfig.json whose extends chain reads files
// configuration files, the last of which maps @far/*.
func extendsChain(files int) map[string]string {
	chain := map[string]string{tsconfigName: `{"extends": "./c1.json"}`}
	for i := 1; i < files-1; i++ {
		chain[fmt.Sprintf("c%d.json", i)] = fmt.Sprintf(`{"extends": "./c%d.json"}`, i+1)
	}
	chain[fmt.Sprintf("c%d.json", files-1)] = `{"compilerOptions": {"paths": {"@far/*": ["far/*"]}}}`
	return chain
}

func TestTSConfigReadsAtMostMaxDocumentsFiles(t *testing.T) {
	assert.Equal(t, []string{"@far/"}, configOf(t, extendsChain(maxDocuments)).aliasPrefixes())
	assert.Empty(t, configOf(t, extendsChain(maxDocuments+1)).aliasPrefixes(), "the file past the cap is not read")
}

func TestTSConfigCountsAFileTwoNamesExtendOnce(t *testing.T) {
	files := extendsChain(maxDocuments - 1)
	files["pad.json"] = `{}`
	files[tsconfigName] = `{"extends": ["./pad", "./pad.json", "./c1.json"]}`
	assert.Equal(t, []string{"@far/"}, configOf(t, files).aliasPrefixes(), "./pad and ./pad.json are one file")
}

func TestTSConfigExtendsAndReferenceOfOneNameReadTheirOwnFiles(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"cfg.json":          `{"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`,
		"cfg/tsconfig.json": `{"compilerOptions": {"paths": {"@lib/*": ["./*"]}}}`,
		"tsconfig.json":     `{"extends": "./cfg", "references": [{"path": "./cfg"}]}`,
	})
	assert.Equal(t, []string{"src/x"}, candidatesOf(t, cfg, "@app/x"))
	assert.Equal(t, []string{"cfg/x"}, candidatesOf(t, cfg, "@lib/x"))
}

func TestTSConfigReadsAFileTwoExtendsShareOnce(t *testing.T) {
	cfg := configOf(t, map[string]string{
		"base.json":     `{"compilerOptions": {"paths": {"@base/*": ["base/*"]}}}`,
		"a.json":        `{"extends": "./base.json", "compilerOptions": {"paths": {"@a/*": ["a/*"]}}}`,
		"b.json":        `{"extends": "./base.json"}`,
		"tsconfig.json": `{"extends": ["./a.json", "./b.json"]}`,
	})
	assert.Equal(t, []string{"@base/"}, cfg.aliasPrefixes(), "b.json still lays base.json over a.json")
}

// unreadableTSConfig returns a project whose tsconfig.json maps @app/* but
// cannot be read.
func unreadableTSConfig(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	testenv.SkipOnWindows(t, "a file without read permission is still readable")
	dir := t.TempDir()
	write(t, dir, tsconfigName, tsconfigWithAlias)
	file := filepath.Join(dir, tsconfigName)
	require.NoError(t, os.Chmod(file, 0o000))
	t.Cleanup(func() { _ = os.Chmod(file, 0o644) })
	return dir
}

func TestTSConfigThatCannotBeReadIsAnError(t *testing.T) {
	_, err := readTSConfig(unreadableTSConfig(t))
	require.ErrorIs(t, err, fs.ErrPermission)
}

func TestReferencedNamesDropsRepeatedNamesBeforeAnyIsLookedUp(t *testing.T) {
	refs := []projectReference{{Path: "./a"}, {Path: "a"}, {Path: "./b/../a"}, {Path: "./b"}}
	got := referencedNames(refs, projectRoot)
	assert.Equal(t, []string{filepath.Join(projectRoot, "a"), filepath.Join(projectRoot, "b")}, got)
}

func TestTSConfigReferenceAlreadyReadThroughExtendsSpendsNoDocument(t *testing.T) {
	files := extendsChain(maxDocuments - 2)
	files["pad.json"] = `{"compilerOptions": {"paths": {"@pad/*": ["pad/*"]}}}`
	files["late.json"] = `{"compilerOptions": {"paths": {"@late/*": ["late/*"]}}}`
	files[tsconfigName] = `{"extends": ["./pad.json", "./c1.json"], "references": [{"path": "./pad.json"}, {"path": "./late.json"}]}`
	assert.Equal(t, []string{"@far/", "@late/", "@pad/"}, configOf(t, files).aliasPrefixes())
}
