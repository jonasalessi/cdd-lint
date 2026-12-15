package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The acceptance suite checks the counting rules of cdd-lint
// at the CLI seam: every test writes a small project, runs `cdd check` and
// reads the JSON report. Expected counts are counted by hand.

// acceptanceLanguage holds what a project of one language needs: its id, the items
// it supports and the files every project of it starts with.
type acceptanceLanguage struct {
	id    string
	items []string
	base  map[string]string
}

var (
	acceptanceTS = acceptanceLanguage{id: "typescript", items: []string{
		"conditional_branch", "switch_case", "conditional_expression", "loop",
		"nested_loop", "logical_operator", "optional_chaining", "exception_handling",
		"contextual_coupling", "function_argument", "inheritance",
	}, base: map[string]string{"tsconfig.json": `{"compilerOptions":{"paths":{"@app/*":["src/*"]}}}`}}
	acceptanceJava = acceptanceLanguage{id: "java", items: []string{
		"conditional_branch", "switch_case", "conditional_expression", "loop",
		"nested_loop", "logical_operator", "exception_handling",
		"contextual_coupling", "function_argument", "inheritance",
	}}
	acceptanceKotlin = acceptanceLanguage{id: "kotlin", items: []string{
		"conditional_branch", "switch_case", "loop", "nested_loop", "logical_operator",
		"optional_chaining", "exception_handling", "contextual_coupling",
		"function_argument", "inheritance",
	}}
	acceptanceGo = acceptanceLanguage{id: "go", items: []string{
		"conditional_branch", "error_check", "switch_case", "loop", "nested_loop",
		"logical_operator", "contextual_coupling", "function_argument",
	}, base: map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n"}}
)

// acceptanceConfig describes one cdd.config.yaml of schema version 2.
// Every language in also gets the same unit mode, items and limits as lang.
type acceptanceConfig struct {
	lang      acceptanceLanguage
	also      []acceptanceLanguage
	unit      string
	items     map[string]string // item id -> YAML value; nil means every item at 1 point
	limit     int
	testLimit int
	tests     []string
	exclude   []string
	extra     string // raw YAML appended at the end
}

func (c acceptanceConfig) yaml() string {
	var b strings.Builder
	b.WriteString("version: 2\nproject_type: greenfield\n")
	c.writeSection(&b, "units", c.unitValue)
	c.writeSection(&b, "items", c.itemsValue)
	c.writeSection(&b, "icp-limits", limitValue(c.limitOr7()))
	if c.testLimit > 0 {
		c.writeSection(&b, "test-icp-limits", limitValue(c.testLimit))
	}
	fmt.Fprintf(&b, "tests: %s\nexclude: %s\ninclude: []\n", yamlList(c.tests), yamlList(c.exclude))
	b.WriteString("enforcement: {block_on_ci: true, legacy_mode: strict_all}\ntimeout: 30s\n")
	b.WriteString("reporter: {format: console, outputFile: null}\n")
	b.WriteString("internal_coupling: {auto_detect: true, packages: []}\n")
	b.WriteString(c.extra)
	return b.String()
}

// languages is lang followed by also.
func (c acceptanceConfig) languages() []acceptanceLanguage {
	return append([]acceptanceLanguage{c.lang}, c.also...)
}

// writeSection writes one per-language section: its key, then each
// language id followed by what value returns for it.
func (c acceptanceConfig) writeSection(b *strings.Builder, key string, value func(acceptanceLanguage) string) {
	b.WriteString(key + ":\n")
	for _, l := range c.languages() {
		b.WriteString("  " + l.id + ":" + value(l))
	}
}

// unitValue is the units entry of every language.
func (c acceptanceConfig) unitValue(acceptanceLanguage) string {
	if c.unit == "" {
		return " type\n"
	}
	return " " + c.unit + "\n"
}

// itemsValue is the items entry of lang under the ".*" pattern.
func (c acceptanceConfig) itemsValue(lang acceptanceLanguage) string {
	return "\n    \".*\":\n" + c.itemLines(lang)
}

// limitValue is a limits entry that sets limit under the ".*" pattern.
func limitValue(limit int) func(acceptanceLanguage) string {
	return func(acceptanceLanguage) string { return fmt.Sprintf("\n    \".*\": %d\n", limit) }
}

func (c acceptanceConfig) limitOr7() int {
	if c.limit == 0 {
		return 7
	}
	return c.limit
}

func (c acceptanceConfig) itemLines(lang acceptanceLanguage) string {
	items := c.items
	if items == nil {
		items = allItemsAt(lang, "1")
	}
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&b, "      %s: %s\n", id, items[id])
	}
	return b.String()
}

func allItemsAt(lang acceptanceLanguage, value string) map[string]string {
	out := make(map[string]string, len(lang.items))
	for _, id := range lang.items {
		out[id] = value
	}
	return out
}

func yamlList(globs []string) string {
	quoted := make([]string, len(globs))
	for i, g := range globs {
		quoted[i] = fmt.Sprintf("%q", g)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// acceptanceProject writes the config, the language base files and files into a
// new temporary directory and returns it.
func acceptanceProject(t *testing.T, cfg acceptanceConfig, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", cfg.yaml())
	for _, lang := range cfg.languages() {
		for rel, src := range lang.base {
			writeFixtureFile(t, dir, rel, src)
		}
	}
	for rel, src := range files {
		writeFixtureFile(t, dir, rel, src)
	}
	return dir
}

// acceptanceRun is one finished `cdd check` with its decoded JSON report.
type acceptanceRun struct {
	report acceptanceReport
	stdout string
	stderr string
	code   int
}

// checkJSON runs `cdd check --all --explain --format json` plus args in dir.
func checkJSON(t *testing.T, dir string, args ...string) acceptanceRun {
	t.Helper()
	all := append([]string{"check", "--all", "--explain", "--format", "json"}, args...)
	stdout, stderr, code := runCdd(t, dir, all...)
	run := acceptanceRun{stdout: stdout, stderr: stderr, code: code}
	require.NoError(t, json.Unmarshal([]byte(stdout), &run.report),
		"stdout is not a JSON report (exit %d)\nstdout: %s\nstderr: %s", code, stdout, stderr)
	return run
}

// measure is checkJSON on a new project made of cfg and files.
func measure(t *testing.T, cfg acceptanceConfig, files map[string]string) acceptanceRun {
	t.Helper()
	return checkJSON(t, acceptanceProject(t, cfg, files))
}
