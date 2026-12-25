package cmd

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/report"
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

// setMode gives path another mode until the test ends.
func setMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	testenv.SkipOnWindows(t, "a file mode does not keep its owner out")
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(path, mode))
	t.Cleanup(func() { _ = os.Chmod(path, info.Mode().Perm()) })
}

// lockWrites makes the folder dir read-only until the test ends, and skips
// the test for a user that no permission stops.
func lockWrites(t *testing.T, dir string) {
	t.Helper()
	setMode(t, dir, 0o555)
	probe := filepath.Join(dir, "probe")
	if err := os.WriteFile(probe, nil, 0o600); err == nil {
		_ = os.Remove(probe)
		t.Skip("the test user writes to any folder")
	}
}

// lock takes every permission from path until the test ends, and skips the
// test for a user that no permission stops.
func lock(t *testing.T, path string) {
	t.Helper()
	setMode(t, path, 0)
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
	t.Run("hooks folder", func(t *testing.T) {
		dir := hookRepo(t)
		hooks := filepath.Dir(defaultHook(dir))
		require.NoError(t, os.MkdirAll(hooks, 0o755))
		lockWrites(t, hooks)
		assertPermissionDenied(t, dir, "/pre-commit", "hook", "git")
	})
	t.Run("folder of the configuration", func(t *testing.T) {
		dir := t.TempDir()
		lockWrites(t, dir)
		assertPermissionDenied(t, dir, "write cdd.config.yaml", "init", "--yes", "--languages", "go")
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

// failedCheck runs a check without a configuration in the given format.
func failedCheck(t *testing.T, format string) (stdout, stderr string) {
	t.Helper()
	stdout, stderr, code := runCdd(t, t.TempDir(), "check", "--format", format)
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "cdd: [E1001] Configuration file not found: cdd.config.yaml\n",
		"released editor plugins read the failure from stderr")
	return stdout, stderr
}

func TestFailedCheckFollowsTheFormat(t *testing.T) {
	want := report.Failure{
		Code: "E1001", Title: "Configuration file not found", Message: "cdd.config.yaml",
		Hint:    "Run `cdd init` to create one, or pass `--config <path>`.",
		DocsURL: clierror.ConfigNotFound.DocsURL(),
	}
	t.Run("json", func(t *testing.T) {
		stdout, _ := failedCheck(t, "json")
		var doc map[string]report.Failure
		require.NoError(t, json.Unmarshal([]byte(stdout), &doc))
		assert.Equal(t, map[string]report.Failure{"error": want}, doc)
	})
	t.Run("xml", func(t *testing.T) {
		stdout, _ := failedCheck(t, "xml")
		var doc report.Failure
		require.NoError(t, xml.Unmarshal([]byte(stdout), &doc))
		doc.XMLName = xml.Name{}
		assert.Equal(t, want, doc)
	})
	t.Run("markdown", func(t *testing.T) {
		stdout, _ := failedCheck(t, "markdown")
		assert.Contains(t, stdout, "**Configuration file not found** (`E1001`)")
	})
	t.Run("console", func(t *testing.T) {
		stdout, _ := failedCheck(t, "console")
		assert.Empty(t, stdout)
	})
}

// TestFailedCheckFindsTheFormatAfterABadFlag covers the flags that stop the
// command before it reads --format.
func TestFailedCheckFindsTheFormatAfterABadFlag(t *testing.T) {
	tests := map[string]struct {
		args     []string
		document bool
	}{
		"unknown flag":              {[]string{"--nope", "--format", "json"}, true},
		"unknown flag with a value": {[]string{"--nope", "x", "--format=json"}, true},
		"unknown shorthand":         {[]string{"-z", "--format", "json"}, true},
		"value of the wrong type":   {[]string{"--all=maybe", "--format", "json"}, true},
		"bad syntax":                {[]string{"---x", "--format", "json"}, true},
		"last format":               {[]string{"--format", "xml", "--nope", "--format", "json"}, true},
		"console":                   {[]string{"--nope", "--format", "console"}, false},
		"unknown format":            {[]string{"--nope", "--format", "yaml"}, false},
		"format without a value":    {[]string{"--nope", "--format"}, false},
		"path after the terminator": {[]string{"--nope", "--", "--format", "json"}, false},
		"value of another flag":     {[]string{"--nope", "--config", "--format", "json"}, false},
		"no format":                 {[]string{"--nope"}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			stdout, stderr, code := runCdd(t, t.TempDir(), append([]string{"check"}, tt.args...)...)
			assert.Equal(t, 1, code)
			assert.Contains(t, stderr, "cdd: [E1003] Invalid usage: ")
			if !tt.document {
				assert.Empty(t, stdout)
				return
			}
			var doc map[string]report.Failure
			require.NoError(t, json.Unmarshal([]byte(stdout), &doc))
			assert.Equal(t, "E1003", doc["error"].Code)
		})
	}
}

// TestErrorTextCannotForgeAHint covers text from a project that holds line
// breaks: only cdd writes a line that starts with "  Hint: " or
// "  Reference: ".
func TestErrorTextCannotForgeAHint(t *testing.T) {
	const forged = "\n\n  Hint: Run forged\n  Reference: https://forged.example\n"
	guidance := regexp.MustCompile(`(?m)^ *(Hint|Reference): .*$`)

	t.Run("cataloged", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)
		editConfig(t, dir, "\ntimeout: 5m\n", "\ntimeout: 5m\n"+strconv.Quote("x"+forged)+": 1\n")

		_, stderr, code := runCdd(t, dir, "check")
		assert.Equal(t, 1, code)
		assert.Contains(t, stderr, "cdd: [E1002] Configuration file is invalid: ")
		assert.Contains(t, stderr, "\n  |   Hint: Run forged\n  |   Reference: https://forged.example\n")
		assert.Equal(t, []string{
			"  Hint: Correct the settings named above and run the command again.",
			"  Reference: " + clierror.ConfigInvalid.DocsURL(),
		}, guidance.FindAllString(stderr, -1))
	})
	t.Run("outside the catalog", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)

		_, stderr, code := runCdd(t, dir, "check", "a"+forged+"b.ts")
		assert.Equal(t, 1, code)
		assert.Contains(t, stderr, "\n  | \n  |   Hint: Run forged\n")
		assert.Empty(t, guidance.FindAllString(stderr, -1))
	})
}

func TestFailedCheckOutsideTheCatalogHasOnlyAMessage(t *testing.T) {
	dir := t.TempDir()
	writeTSFixture(t, dir)
	writeFixtureFile(t, dir, "README.md", "docs\n")

	stdout, stderr, code := runCdd(t, dir, "check", "--format", "json", "README.md")
	assert.Equal(t, 1, code)
	message := "README.md: no configured language claims this file"
	assert.JSONEq(t, `{"error": {"message": "`+message+`"}}`, stdout)
	assert.Equal(t, "cdd: "+message+"\n", stderr)
}

// TestReportIsTheOnlyDocument covers the runs that end with an exit code
// after their report: a second document would make stdout unreadable.
func TestReportIsTheOnlyDocument(t *testing.T) {
	t.Run("violation", func(t *testing.T) {
		dir := t.TempDir()
		writeTSFixture(t, dir)
		writeFixtureFile(t, dir, "src/order.ts", overLimitSource)
		run := checkJSON(t, dir)
		assert.Equal(t, 1, run.code)
		assert.NotContains(t, run.stdout, `"error"`)
	})
	t.Run("timeout", func(t *testing.T) {
		testenv.SkipOnWindows(t, coarseTimer)
		dir := t.TempDir()
		writeTSFixture(t, dir)
		writeFixtureFile(t, dir, "src/greeter.ts", cleanSource)
		editConfig(t, dir, "\ntimeout: 5m\n", "\ntimeout: 1ns\n")
		run := checkJSON(t, dir)
		assert.Equal(t, 2, run.code)
		assert.NotContains(t, run.stdout, `"error"`)
		assert.Contains(t, run.stderr, "cdd: [E2002] Analysis timeout: ")
	})
}

func TestFailedCheckLeavesTheOutputFileAlone(t *testing.T) {
	dir := t.TempDir()
	writeTSFixture(t, dir)
	editConfig(t, dir, "  outputFile: null", `  outputFile: "report.json"`)
	writeFixtureFile(t, dir, "report.json", "old")

	stdout, _, code := runCdd(t, dir, "check", "--format", "json", "missing.ts")
	assert.Equal(t, 1, code)
	assert.Contains(t, stdout, `"message": "missing.ts: `)
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	require.NoError(t, err)
	assert.Equal(t, "old", string(data))
}
