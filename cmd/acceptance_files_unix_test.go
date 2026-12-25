//go:build unix

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

// linkToFifo makes a named pipe at pipe and a symlink to it at link, both
// slash paths under dir.
func linkToFifo(t *testing.T, dir, link, pipe string) {
	t.Helper()
	pipePath := filepath.Join(dir, filepath.FromSlash(pipe))
	linkPath := filepath.Join(dir, filepath.FromSlash(link))
	require.NoError(t, os.MkdirAll(filepath.Dir(linkPath), 0o755))
	testenv.Fifo(t, pipePath)
	require.NoError(t, os.Symlink(pipePath, linkPath))
}

func TestAcceptanceConfigThatIsNotARegularFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "src/a.ts", "export const a = 1;\n")
	linkToFifo(t, dir, "cdd.config.yaml", "config.pipe")

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "not a regular file")
}

func TestAcceptanceMeasuredSourceThatIsNotARegularFileFailsTheRun(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export const a = 1;\n",
	})
	linkToFifo(t, dir, "src/b.ts", "source.pipe")

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "src/b.ts")
	assert.Contains(t, stderr, "not a regular file")
}

func TestAcceptanceExcludedSourceThatIsNotARegularFileIsSkipped(t *testing.T) {
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", exclude: []string{"generated/**"}}
	dir := acceptanceProject(t, cfg, map[string]string{"src/a.ts": "export const a = 1;\n"})
	require.NoError(t, os.Mkdir(filepath.Join(dir, "generated"), 0o755))
	testenv.Fifo(t, filepath.Join(dir, "generated", "b.ts"))

	run := checkJSON(t, dir)

	assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.True(t, run.hasUnit("src/a.ts"))
}

func TestAcceptanceGoModThatIsNotARegularFileIsIgnored(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"pkg/a.go": "package pkg\n\ntype T struct{}\n",
	})
	linkToFifo(t, dir, "pkg/go.mod", "gomod.pipe")

	run := checkJSON(t, dir)

	assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.True(t, run.hasUnit("T"))
}

func TestAcceptanceRootGoModThatIsNotARegularFileIsIgnored(t *testing.T) {
	t.Run("check", func(t *testing.T) {
		dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
			"a.go": "package main\n\ntype T struct{}\n",
		})
		require.NoError(t, os.Remove(filepath.Join(dir, "go.mod")))
		linkToFifo(t, dir, "go.mod", "gomod.pipe")

		run := checkJSON(t, dir)

		assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
		assert.True(t, run.hasUnit("T"))
	})

	t.Run("init", func(t *testing.T) {
		dir := t.TempDir()
		writeFixtureFile(t, dir, "a.go", "package main\n\ntype T struct{}\n")
		linkToFifo(t, dir, "go.mod", "gomod.pipe")

		_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "go")

		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.Empty(t, loadConfig(t, dir).InternalCoupling.Packages)
	})
}

func TestAcceptanceControlCharsInPathsAreEscaped(t *testing.T) {
	const ansi = "\x1b[31mRED\x1b[0m"
	const escaped = `\x1b[31mRED\x1b[0m`

	t.Run("broken symlink error escapes control characters", func(t *testing.T) {
		dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
			"a.go": "package main\n\ntype T struct{}\n",
		})
		require.NoError(t, os.Symlink(filepath.Join(dir, "missing.go"), filepath.Join(dir, "bad"+ansi+".go")))

		_, stderr, code := runCdd(t, dir, "check")

		assert.Equal(t, 1, code)
		assert.NotContains(t, stderr, "\x1b")
		assert.Contains(t, stderr, "bad"+escaped+".go")
	})

	t.Run("outputFile receipt escapes control characters", func(t *testing.T) {
		dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
			"a.go": "package main\n\ntype T struct{}\n",
		})
		editConfig(t, dir, "outputFile: null", `outputFile: "out\e[31mRED\e[0m.txt"`)

		stdout, stderr, code := runCdd(t, dir, "check")

		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.NotContains(t, stdout, "\x1b")
		assert.Contains(t, stdout, "Report written to out"+escaped+".txt")
	})

	t.Run("markdown report escapes control characters in file path", func(t *testing.T) {
		dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
			"file" + ansi + ".go": "package main\n\ntype T struct{}\n",
		})

		stdout, stderr, code := runCdd(t, dir, "check", "--all", "--format", "markdown")

		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.NotContains(t, stdout, "\x1b")
		assert.Contains(t, stdout, "file"+escaped+".go")
	})

	t.Run("hook git install and remove escape control characters in core.hooksPath", func(t *testing.T) {
		dir := hookRepo(t)
		gitRun(t, dir, "config", "core.hooksPath", "hooks"+ansi)

		stdout, stderr, code := runCdd(t, dir, "hook", "git")
		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.NotContains(t, stdout, "\x1b")
		assert.Contains(t, stdout, "hooks"+escaped)

		stdout, stderr, code = runCdd(t, dir, "hook", "git", "--remove")
		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.NotContains(t, stdout, "\x1b")
		assert.Contains(t, stdout, "hooks"+escaped)
	})
}
