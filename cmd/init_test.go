package cmd

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
	"github.com/jonasalessi/cdd-lint/internal/languages"
	"github.com/jonasalessi/cdd-lint/internal/prompt"
	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

// update rewrites command-output golden files.
var update = flag.Bool("update", false, "rewrite command-output golden files")

// The e2e tests drive the real registry through --languages, so they name
// real ids.
const (
	langGo         config.Language = "go"
	langJava       config.Language = "java"
	langTypeScript config.Language = "typescript"
)

// specs is the real registry, as cmd wires it.
func specs() []config.LanguageSpec {
	return languages.Specs()
}

// runCdd executes the command tree inside dir, keeping stdout and stderr
// apart so a test can tell a warning from the receipt. Every case passes
// --yes: the questions need a terminal, and a test binary must never depend
// on inheriting one.
func runCdd(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Chdir(dir)
	var outBuf, errBuf bytes.Buffer
	root := newRootCmd()
	root.SetIn(strings.NewReader(""))
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	code = execute(root, args, &errBuf)
	return outBuf.String(), errBuf.String(), code
}

// silentCmd is a bare command whose two streams a test can read back.
func silentCmd() (c *cobra.Command, stdout, stderr *bytes.Buffer) {
	c = &cobra.Command{}
	stdout, stderr = &bytes.Buffer{}, &bytes.Buffer{}
	c.SetOut(stdout)
	c.SetErr(stderr)
	return c, stdout, stderr
}

// writeGoFixture lays out a minimal Go project.
func writeGoFixture(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte("module example.com/fixture\n\ngo 1.23\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"),
		[]byte("package main\n\nfunc main() {}\n"), 0o644))
}

// loadConfig loads and validates the file the command wrote.
func loadConfig(t *testing.T, dir string) *config.Config {
	t.Helper()
	cfg, err := config.Load(filepath.Join(dir, "cdd.config.yaml"))
	require.NoError(t, err)
	issues := config.Validate(cfg, specs())
	require.False(t, issues.HasErrors(), "issues: %v", issues)
	return cfg
}

// TestDogfoodConfigValidates mirrors the CI gate: the file this repository
// uses on itself is hand-tuned for a legacy code base, so it is not what init
// writes, but it must load and validate without a single warning.
func TestDogfoodConfigValidates(t *testing.T) {
	path, err := filepath.Abs(filepath.Join("..", "cdd.config.yaml"))
	require.NoError(t, err)

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.Empty(t, config.Validate(cfg, specs()), "the dogfood file must validate without warnings")
}

func TestInitYesDetectsGoProject(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)

	stdout, stderr, code := runCdd(t, dir, "init", "--yes")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stdout, "Created cdd.config.yaml")
	assert.NotContains(t, stderr, "no analyzer")

	cfg := loadConfig(t, dir)
	require.Len(t, cfg.Items, 1)
	assert.Contains(t, cfg.Items, langGo)
	assert.Equal(t, config.UnitType, cfg.Units[langGo])
	assert.Equal(t, 7, cfg.ICPLimits[langGo][0].Limit)
	assert.Equal(t, 10, cfg.TestICPLimits[langGo][0].Limit)
	assert.Equal(t, []string{"**/*_test.go"}, cfg.Tests)
	assert.Equal(t, []string{"example.com/fixture"}, cfg.InternalCoupling.Packages)
	assert.Equal(t, config.ProjectGreenfield, cfg.ProjectType)
}

func TestInitNeverWarnsAboutTheGoAnalyzer(t *testing.T) {
	tests := map[string][]string{
		"automatically detected": nil,
		"explicitly selected":    {"--languages", "go"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeGoFixture(t, dir)
			args = append([]string{"init", "--yes"}, args...)

			_, stderr, code := runCdd(t, dir, args...)

			require.Equal(t, 0, code, "stderr: %s", stderr)
			assert.NotContains(t, stderr, "no analyzer")
			assert.Contains(t, loadConfig(t, dir).Items, langGo)
		})
	}
}

func TestInitFullFlagsMatchesGolden(t *testing.T) {
	// Read the golden file before runCdd, which leaves the package directory.
	goldenPath, err := filepath.Abs(filepath.Join("testdata", "golden", "greenfield-java-kotlin.yaml"))
	require.NoError(t, err)
	want, _ := os.ReadFile(goldenPath)

	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes",
		"--languages", "java,kotlin",
		"--project-type", "greenfield",
		"--limit", "10",
		"--items", "conditional_branch,switch_case,loop,exception_handling,contextual_coupling,inheritance",
		"--packages", "com.acme",
		"--force",
	)
	require.Equal(t, 0, code, "stderr: %s", stderr)

	got, err := os.ReadFile(filepath.Join(dir, "cdd.config.yaml"))
	require.NoError(t, err)
	if *update {
		require.NoError(t, os.WriteFile(goldenPath, got, 0o644))
		want = got
	}
	assert.Equal(t, string(want), string(got))
}

func TestInitTypeScriptMatchesGolden(t *testing.T) {
	// The real registry must drive this test. Synthetic language fixtures do
	// not cover TypeScript's descriptions, package example, or file defaults.
	path, err := filepath.Abs(filepath.Join("testdata", "golden", "greenfield-typescript.yaml"))
	require.NoError(t, err)
	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "typescript")
	require.Equal(t, 0, code, "stderr: %s", stderr)

	got, err := os.ReadFile(filepath.Join(dir, "cdd.config.yaml"))
	require.NoError(t, err)

	if *update {
		require.NoError(t, os.WriteFile(path, got, 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(want), string(got),
		"real TypeScript defaults drifted; run go test ./cmd -run TestInitTypeScriptMatchesGolden -update")
}

func TestInitItemsFlagFilteredPerLanguage(t *testing.T) {
	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes",
		"--languages", "go,java",
		"--items", "conditional_branch,error_check,exception_handling,contextual_coupling",
	)
	require.Equal(t, 0, code, "stderr: %s", stderr)

	cfg := loadConfig(t, dir)
	assert.Len(t, cfg.Items[langGo][0].Items, 3, "exception_handling is not supported by go")
	assert.Len(t, cfg.Items[langJava][0].Items, 3, "error_check is not supported by java")
	assert.Contains(t, cfg.Items[langJava][0].Items, config.ItemExceptionHandling)
}

func TestInitMixedProjectJoinsTestsAndExcludes(t *testing.T) {
	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "go,typescript")
	require.Equal(t, 0, code, "stderr: %s", stderr)

	cfg := loadConfig(t, dir)
	assert.Contains(t, cfg.Tests, "**/*_test.go")
	assert.Contains(t, cfg.Tests, "**/*.test.ts")
	assert.Contains(t, cfg.Exclude, "**/vendor/**/*.go", "a Go glob reaches only Go files")
	assert.Contains(t, cfg.Exclude, "**/node_modules/**/*.ts")
	assert.Contains(t, cfg.Exclude, "**/*.pb.go", "a glob that names a Go extension is kept")
	assert.NotContains(t, cfg.Exclude, "**/vendor/**")
	assert.Equal(t, config.UnitFile, cfg.Units[langTypeScript])
	assert.Equal(t, config.UnitType, cfg.Units[langGo])
}

func TestInitMixedProjectKeepsTheJavaTestGlobOffTypeScript(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "src/test/java/com/acme/AppTest.java", "package com.acme;\n\npublic class AppTest {}\n")
	writeFixtureFile(t, dir, "src/test/web/helper.ts", "export const helper = 1;\n")
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "java,typescript")
	require.Equal(t, 0, code, "stderr: %s", stderr)

	run := checkJSON(t, dir)

	assert.Equal(t, "test", run.unit(t, "AppTest").Side)
	assert.Equal(t, "production", run.unit(t, "src/test/web/helper.ts").Side, "**/src/test/** is a Java glob")
}

func TestInitMeasureOnlyDisablesCI(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--project-type", "legacy", "--legacy-mode", "measure_only")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	cfg := loadConfig(t, dir)
	assert.False(t, cfg.Enforcement.BlockOnCI)
	assert.Equal(t, "measure_only", cfg.Enforcement.LegacyMode)
}

// TC-M6
func TestInitLegacyStrictAllBlocksCI(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--project-type", "legacy", "--legacy-mode", "strict_all")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	cfg := loadConfig(t, dir)
	assert.True(t, cfg.Enforcement.BlockOnCI)
	assert.Equal(t, "strict_all", cfg.Enforcement.LegacyMode)
}

func TestInitNoLanguagesFails(t *testing.T) {
	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "--languages")
	assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
}

func TestInitUnknownLanguageFails(t *testing.T) {
	dir := t.TempDir()
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "cobol")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "cobol")
	assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
}

func TestInitUnreadableDirectoryFails(t *testing.T) {
	testenv.SkipOnWindows(t, "a directory without permissions is still listed")
	dir := t.TempDir()
	writeGoFixture(t, dir)
	locked := filepath.Join(dir, "locked")
	require.NoError(t, os.Mkdir(locked, 0o000))
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("the test user reads any directory")
	}

	_, stderr, code := runCdd(t, dir, "init", "--yes")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "cdd: [E2001] Permission denied: detect: ")
	assert.Contains(t, stderr, "locked")
	assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
}

func TestInitExistingFileGuard(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	path := filepath.Join(dir, "cdd.config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o644))

	_, stderr, code := runCdd(t, dir, "init", "--yes")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "cdd: [E1004] Configuration file already exists: cdd.config.yaml\n")
	assert.Contains(t, stderr, "--force")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "old", string(data))

	_, stderr, code = runCdd(t, dir, "init", "--yes", "--force")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "version: 2")
}

func TestInitPointsFlagErrors(t *testing.T) {
	tests := map[string]struct{ flag, wantErr string }{
		"missing separator": {"loop", "expected id=value"},
		"not a number":      {"loop=heavy", "is not a whole number"},
		"a fraction":        {"loop=0.5", "is not a whole number"},
		"negative":          {"loop=-1", "must be 0 or more"},
		"unknown item":      {"karma=2", "unknown item"},
		"go does not count it": {
			"exception_handling=2", "which no selected language counts",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeGoFixture(t, dir)
			_, stderr, code := runCdd(t, dir, "init", "--yes", "--points", tt.flag)
			assert.Equal(t, 1, code)
			assert.Contains(t, stderr, tt.wantErr)
			assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
		})
	}
}

func TestInitPointsFlagSetsZero(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--points", "loop=0")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Equal(t, 0, loadConfig(t, dir).Items[langGo][0].Items[config.ItemLoop].Points)
}

func TestInitUnknownLegacyModeOnGreenfield(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--project-type", "greenfield", "--legacy-mode", "measur_only")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "is not one of")
	assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
}

func TestInitOutputFlag(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	stdout, stderr, code := runCdd(t, dir, "init", "--yes", "--output", "other.yaml")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stdout, "Created other.yaml")
	assert.FileExists(t, filepath.Join(dir, "other.yaml"))
	assert.NoFileExists(t, filepath.Join(dir, "cdd.config.yaml"))
}

func TestInitNoDefaultExcludes(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--no-default-excludes")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Empty(t, loadConfig(t, dir).Exclude)
}

func TestInitLimitOutsideBandWarns(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	stdout, stderr, code := runCdd(t, dir, "init", "--yes", "--limit", "50")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stderr, "warning: limit 50 is outside")
	assert.Contains(t, stdout, "limit: 50")
}

func TestInitTimeoutFlag(t *testing.T) {
	dir := t.TempDir()
	writeGoFixture(t, dir)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--timeout", "30s")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	data, err := os.ReadFile(filepath.Join(dir, "cdd.config.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "\ntimeout: 30s\n")

	_, stderr, code = runCdd(t, dir, "init", "--yes", "--force", "--timeout", "-1s")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "timeout")
}

func TestInitScanTimeoutTruncation(t *testing.T) {
	t.Run("with --languages the result is unaffected", func(t *testing.T) {
		testenv.SkipOnWindows(t, coarseTimer)
		dir := t.TempDir()
		writeGoFixture(t, dir)
		_, stderr, code := runCdd(t, dir, "init", "--yes", "--scan-timeout", "1ns", "--languages", "go")
		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.Contains(t, stderr, "scan stopped")
		cfg := loadConfig(t, dir)
		assert.Contains(t, cfg.Items, langGo)
	})
	t.Run("without --languages nothing is detected in time", func(t *testing.T) {
		testenv.SkipOnWindows(t, coarseTimer)
		dir := t.TempDir()
		writeGoFixture(t, dir)
		_, stderr, code := runCdd(t, dir, "init", "--yes", "--scan-timeout", "1ns")
		assert.Equal(t, 1, code)
		assert.Contains(t, stderr, "scan stopped")
		assert.Contains(t, stderr, "--languages")
	})
	t.Run("a zero budget leaves the scan unbounded", func(t *testing.T) {
		dir := t.TempDir()
		writeGoFixture(t, dir)
		_, stderr, code := runCdd(t, dir, "init", "--yes", "--scan-timeout", "0")
		require.Equal(t, 0, code, "stderr: %s", stderr)
		assert.NotContains(t, stderr, "scan stopped")
		assert.NotContains(t, stderr, "no analyzer")
		assert.Contains(t, loadConfig(t, dir).Items, langGo)
	})
}

func TestGuardExisting(t *testing.T) {
	t.Run("force short-circuits the stat", func(t *testing.T) {
		c, _, _ := silentCmd()
		force, done, err := guardExisting(c, filepath.Join(t.TempDir(), "nope.yaml"), true, false)
		require.NoError(t, err)
		assert.True(t, force)
		assert.False(t, done)
	})
	t.Run("a missing file needs no force", func(t *testing.T) {
		c, _, _ := silentCmd()
		force, done, err := guardExisting(c, filepath.Join(t.TempDir(), "nope.yaml"), false, false)
		require.NoError(t, err)
		assert.False(t, force)
		assert.False(t, done)
	})
	t.Run("a stat failure other than not-exist is reported", func(t *testing.T) {
		testenv.SkipOnWindows(t, "a path below a regular file is reported as not existing")
		dir := t.TempDir()
		file := filepath.Join(dir, "regular")
		require.NoError(t, os.WriteFile(file, nil, 0o644))
		c, _, _ := silentCmd()
		_, _, err := guardExisting(c, filepath.Join(file, "cdd.config.yaml"), false, false)
		assert.Error(t, err, "a path below a regular file is not ErrNotExist")
	})
	t.Run("an existing file without a terminal asks for --force", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cdd.config.yaml")
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		c, _, _ := silentCmd()
		_, _, err := guardExisting(c, path, false, false)
		assertCataloged(t, clierror.ConfigExists, err)
		assert.ErrorIs(t, err, initcmd.ErrExists)
	})
}

func TestOverwriteAnswer(t *testing.T) {
	terminalGone := errors.New("terminal gone")
	tests := map[string]struct {
		overwrite bool
		askErr    error
		wantForce bool
		wantDone  bool
		wantErr   error
		wantOut   string
	}{
		"yes forces the write":                 {overwrite: true, wantForce: true},
		"no ends the command without a write":  {wantDone: true, wantOut: "aborted\n"},
		"ctrl-c exits with the interrupt code": {askErr: prompt.ErrAborted, wantErr: exitCodeError{code: exitCtrlC}},
		"a prompt failure is passed on":        {askErr: terminalGone, wantErr: terminalGone},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c, stdout, _ := silentCmd()

			force, done, err := overwriteAnswer(c, tt.overwrite, tt.askErr)

			assert.Equal(t, tt.wantErr, err)
			assert.Equal(t, tt.wantForce, force)
			assert.Equal(t, tt.wantDone, done)
			assert.Equal(t, tt.wantOut, stdout.String())
		})
	}
}

func TestGatherDefaults(t *testing.T) {
	t.Run("detection fills the languages and packages", func(t *testing.T) {
		dir := t.TempDir()
		writeGoFixture(t, dir)
		t.Chdir(dir)
		a, det, err := gatherDefaults(t.Context(), initcmd.Answers{}, 4*time.Second, specs())
		require.NoError(t, err)
		assert.False(t, det.Truncated)
		assert.Equal(t, []config.Language{langGo}, a.Languages)
		assert.Equal(t, []string{"example.com/fixture"},
			a.PackagesByLanguage[langGo])
	})
	t.Run("flags win over detection", func(t *testing.T) {
		dir := t.TempDir()
		writeGoFixture(t, dir)
		t.Chdir(dir)
		given, err := flagAnswers(&initOptions{
			languages: []string{" java ", ""},
			items:     []string{"loop", " switch_case "},
			packages:  []string{"com.acme"},
			points:    []string{"loop = 2"},
		}, specs())
		require.NoError(t, err)
		a, _, err := gatherDefaults(t.Context(), given, 0, specs())
		require.NoError(t, err)
		assert.Equal(t, []config.Language{langJava}, a.Languages)
		assert.Equal(t, []config.ItemID{config.ItemLoop, config.ItemSwitchCase}, a.Items)
		assert.Equal(t, []string{"com.acme"}, a.Packages)
		assert.Nil(t, a.PackagesByLanguage, "an explicit --packages skips package detection")
		assert.Equal(t, map[config.ItemID]int{config.ItemLoop: 2}, a.Points)
	})
}

func TestGatherDefaultsScanTimeoutCancelsPackageDetection(t *testing.T) {
	t.Chdir(t.TempDir())
	spec := config.LanguageSpec{
		ID:         "alpha",
		Extensions: []string{".alpha"},
		DetectPackages: func(ctx context.Context, _ string) ([]string, error) {
			<-ctx.Done()
			return []string{"partial.prefix"}, ctx.Err()
		},
	}

	a, det, err := gatherDefaults(t.Context(), initcmd.Answers{Languages: []config.Language{"alpha"}},
		20*time.Millisecond, []config.LanguageSpec{spec})

	require.NoError(t, err)
	assert.True(t, det.Truncated)
	assert.Equal(t, []string{"partial.prefix"}, a.PackagesByLanguage["alpha"])
}

func TestGatherDefaultsPassesAPackageDetectionFailureOn(t *testing.T) {
	t.Chdir(t.TempDir())
	unreadable := errors.New("go.mod: permission denied")
	spec := config.LanguageSpec{
		ID:         "alpha",
		Extensions: []string{".alpha"},
		DetectPackages: func(context.Context, string) ([]string, error) {
			return nil, unreadable
		},
	}

	_, det, err := gatherDefaults(t.Context(), initcmd.Answers{Languages: []config.Language{"alpha"}},
		0, []config.LanguageSpec{spec})

	require.ErrorIs(t, err, unreadable)
	assert.False(t, det.Truncated, "a failure is not a scan cut short")
}

func TestUnavailableAnalyzerWarnings(t *testing.T) {
	noAnalyzer := analyze.Language{Spec: config.LanguageSpec{ID: "alpha"}}
	withAnalyzer := analyze.Language{
		Spec:        config.LanguageSpec{ID: "beta"},
		NewAnalyzer: func(analyze.Options) analyze.Analyzer { return nil },
	}
	notConfigured := analyze.Language{Spec: config.LanguageSpec{ID: "gamma"}}
	cfg := &config.Config{Items: map[config.Language]config.PatternItems{"alpha": nil, "beta": nil}}

	warnings := unavailableAnalyzerWarnings(cfg, []analyze.Language{noAnalyzer, withAnalyzer, notConfigured})

	assert.Equal(t, []string{"no analyzer for alpha yet"}, warnings)
}

func TestWriteConfig(t *testing.T) {
	answers := func() initcmd.Answers {
		return initcmd.Answers{Languages: []config.Language{langGo}, DefaultExcludes: true}
	}
	t.Run("a build error never touches the file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cdd.config.yaml")
		a := answers()
		a.Limit = -1
		c, _, _ := silentCmd()
		assert.ErrorContains(t, writeConfig(c, a, specs(), configTarget{path: path}), "at least 1")
		assert.NoFileExists(t, path)
	})
	t.Run("warnings go to stderr and the receipt to stdout", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cdd.config.yaml")
		a := answers()
		a.Limit = 50
		c, stdout, stderr := silentCmd()
		require.NoError(t, writeConfig(c, a, specs(), configTarget{path: path}))
		assert.Contains(t, stderr.String(), "warning: limit 50 is outside")
		assert.Contains(t, stdout.String(), "Created "+path)
	})
	t.Run("an existing file asks for --force", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cdd.config.yaml")
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		c, _, _ := silentCmd()
		assertCataloged(t, clierror.ConfigExists, writeConfig(c, answers(), specs(), configTarget{path: path}))
	})
	t.Run("a write failure is passed through", func(t *testing.T) {
		c, _, _ := silentCmd()
		path := filepath.Join(t.TempDir(), "missing", "cdd.config.yaml")
		assert.Error(t, writeConfig(c, answers(), specs(), configTarget{path: path}))
	})
}

func TestSummary(t *testing.T) {
	cfg, _, err := initcmd.Build(initcmd.Answers{
		Languages: []config.Language{langGo, langJava},
		Items:     []config.ItemID{config.ItemLoop, config.ItemErrorCheck, config.ItemInheritance},
	}, specs())
	require.NoError(t, err)
	assert.Equal(t,
		"Created cdd.config.yaml — languages: go, java · project: greenfield · limit: 7 · items: 3",
		summary("cdd.config.yaml", cfg, specs()),
		"the item count is the union across languages")
}

func TestParsePointsFlags(t *testing.T) {
	t.Run("no pairs means no overrides", func(t *testing.T) {
		got, err := parsePointsFlags(nil)
		require.NoError(t, err)
		assert.Nil(t, got)
	})
	t.Run("spaces around both halves are trimmed", func(t *testing.T) {
		got, err := parsePointsFlags([]string{" loop = 2 "})
		require.NoError(t, err)
		assert.Equal(t, map[config.ItemID]int{config.ItemLoop: 2}, got)
	})
}

func TestToLanguagesAndItems(t *testing.T) {
	assert.Nil(t, toLanguages(nil))
	assert.Nil(t, toItems([]string{"", "  "}))
	assert.Equal(t, []config.Language{langGo}, toLanguages([]string{" go ", " "}))
	assert.Equal(t, []config.ItemID{config.ItemLoop}, toItems([]string{"", " loop "}))
}
