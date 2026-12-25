package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

// assertCataloged checks that err is one occurrence of def.
func assertCataloged(t *testing.T, def clierror.Def, err error) {
	t.Helper()
	known, ok := errors.AsType[*clierror.Error](err)
	require.True(t, ok, "not a cataloged error: %v", err)
	assert.Equal(t, def, known.Def)
}

func TestInvalidUsage(t *testing.T) {
	tests := map[string]struct {
		args          []string
		message, hint string
	}{
		"unknown flag": {
			[]string{"check", "--nope"},
			"unknown flag: --nope", "Run `cdd check --help` to see its flags.",
		},
		"flag of the wrong type": {
			[]string{"init", "--limit", "many"},
			`invalid argument "many" for "--limit" flag`, "Run `cdd init --help` to see its flags.",
		},
		"unknown format": {
			[]string{"check", "--format", "yaml"},
			`--format: "yaml" is not one of console, json, xml, markdown`, "Run `cdd check --help` to see its flags.",
		},
		"staged with paths": {
			[]string{"check", "--staged", "src"},
			"--staged takes no paths", "Drop the paths, or drop `--staged`.",
		},
		"path outside the project": {
			[]string{"check", filepath.Join("..", "a.ts")},
			"is outside ., the directory of the configuration", "Name paths under that directory",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, stderr, code := runCdd(t, t.TempDir(), tt.args...)
			assert.Equal(t, 1, code)
			assert.Contains(t, stderr, "cdd: [E1003] Invalid usage: ")
			assert.Contains(t, stderr, tt.message)
			assert.Contains(t, stderr, "\n  Hint: "+tt.hint)
			assert.Contains(t, stderr, "docs/errors.md#e1003\n")
		})
	}
}

// TestInitChecksFlagsBeforeTheProject covers every flag value that is wrong
// in any project. An existing configuration shows the order: a run that got
// as far as the target file would report that file instead.
func TestInitChecksFlagsBeforeTheProject(t *testing.T) {
	tests := map[string]struct{ flag, value, want string }{
		"languages":    {"--languages", "rust", `language "rust" is not one of`},
		"project type": {"--project-type", "brownfield", `project type "brownfield" is not one of`},
		"legacy mode":  {"--legacy-mode", "strict", `legacy mode "strict" is not one of`},
		"limit":        {"--limit", "-1", "limit -1 must be at least 1"},
		"items":        {"--items", "karma", `item "karma" is not one of`},
		"points shape": {"--points", "loop", "expected id=value"},
		"points item":  {"--points", "karma=1", `points for unknown item "karma"`},
		"points value": {"--points", "loop=-1", "must be 0 or more"},
		"timeout":      {"--timeout", "-1s", "timeout -1s must not be negative"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "cdd.config.yaml"), nil, 0o644))

			_, stderr, code := runCdd(t, dir, "init", "--yes", tt.flag, tt.value)
			assert.Equal(t, 1, code)
			assert.Contains(t, stderr, "cdd: [E1003] Invalid usage: ")
			assert.Contains(t, stderr, tt.want)
		})
	}
}

// lock takes every permission from path until the test ends, and skips the
// test for a user that no permission stops.
func lock(t *testing.T, path string) {
	t.Helper()
	testenv.SkipOnWindows(t, "a file mode does not keep its owner out")
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(path, 0))
	t.Cleanup(func() { _ = os.Chmod(path, info.Mode().Perm()) })
	if f, err := os.Open(path); err == nil {
		_ = f.Close()
		t.Skip("the test user opens any file")
	}
}

func TestPermissionDenied(t *testing.T) {
	t.Run("configuration", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)
		lock(t, filepath.Join(dir, "cdd.config.yaml"))
		assertPermissionDenied(t, dir, "cdd.config.yaml", "check")
	})
	t.Run("source file", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)
		writeFixtureFile(t, dir, "src/greeter.ts", cleanSource)
		lock(t, filepath.Join(dir, "src", "greeter.ts"))
		assertPermissionDenied(t, dir, "greeter.ts", "check")
	})
	t.Run("report", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)
		writeFixtureFile(t, dir, "src/greeter.ts", cleanSource)
		editConfig(t, dir, "  outputFile: null", `  outputFile: "report.md"`)
		writeFixtureFile(t, dir, "report.md", "old")
		lock(t, filepath.Join(dir, "report.md"))
		assertPermissionDenied(t, dir, "report.md", "check")
	})
	t.Run("git hook", func(t *testing.T) {
		dir := hookRepo(t)
		writeFixtureFile(t, dir, ".git/hooks/pre-commit", "#!/bin/sh\n")
		lock(t, defaultHook(dir))
		assertPermissionDenied(t, dir, "pre-commit", "hook", "git")
	})
}

// assertPermissionDenied runs cdd in dir and expects it to name path.
func assertPermissionDenied(t *testing.T, dir, path string, args ...string) {
	t.Helper()
	_, stderr, code := runCdd(t, dir, args...)
	assert.Equal(t, 1, code)
	assert.Regexp(t, `cdd: \[E2001\] Permission denied: .*`+regexp.QuoteMeta(path)+"\n", stderr)
	assert.Contains(t, stderr, "docs/errors.md#e2001\n")
}
