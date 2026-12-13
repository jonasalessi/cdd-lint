package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// goSplitType is a Go type T whose declaration is in a.go and one method in
// b.go; other.go holds an unrelated type.
var goSplitType = map[string]string{
	"pkg/a.go":     "package pkg\n\ntype T struct{ n int }\n\nfunc (t T) A() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	"pkg/b.go":     "package pkg\n\nfunc (t T) B(m Money) int {\n\tfor i := 0; i < t.n; i++ {\n\t}\n\treturn m.c\n}\n",
	"pkg/money.go": "package pkg\n\ntype Money struct{ c int }\n",
	"pkg/other.go": "package pkg\n\ntype Other struct{}\n",
}

func TestAcceptanceNarrowedRunCountsTheWholeUnit(t *testing.T) { // US-87, US-88
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, goSplitType)
	run := checkJSON(t, dir, "pkg/b.go")
	unit := run.unit(t, "T")
	assert.Equal(t, 1, unit.count("conditional_branch"), "the method in a.go is counted too")
	assert.Equal(t, 1, unit.count("loop"))
	assert.Equal(t, 1, unit.count("contextual_coupling"), "Money resolves from a file outside the scope")
	assert.False(t, run.hasUnit("Other"), "units without code in the scope are not reported")
	assert.False(t, run.hasUnit("Money"))
}

func TestAcceptanceNarrowedRunMatchesTheFullRun(t *testing.T) { // US-87
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, goSplitType)
	full := checkJSON(t, dir).unit(t, "T")
	narrowed := checkJSON(t, dir, "pkg/a.go").unit(t, "T")
	assert.Equal(t, full.Total, narrowed.Total)
	assert.Equal(t, full.Items, narrowed.Items)
}

func TestAcceptanceNarrowedRunListsTheUncoveredConstructsOfItsUnitsOnly(t *testing.T) { // US-80, US-87
	files := withFiles(goSplitType, map[string]string{
		"pkg/b.go": "package pkg\n\nfunc (t T) B(m Money) int {\n\tfor i := 0; i < t.n; i++ {\n\t}\n\treturn m.c\n}\n\n" +
			"type U struct{}\n\nfunc (U) C(xs []int) {\n\tfor range xs {\n\t}\n}\n\n" +
			"func Free(n int) {\n\tswitch n {\n\tcase 1:\n\t}\n}\n",
	})
	items := map[string]string{"conditional_branch": "1", "contextual_coupling": "1"}
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo, items: items}, files)

	narrowed := checkJSON(t, dir, "pkg/a.go")
	loop, ok := narrowed.report.uncovered("loop")
	require.True(t, ok)
	assert.Equal(t, 1, loop.Count, "the loop of T in b.go, not the one of U")
	_, listed := narrowed.report.uncovered("case")
	assert.False(t, listed, "b.go (outside types) has no code in the scope")

	full, _ := checkJSON(t, dir).report.uncovered("loop")
	assert.Equal(t, 2, full.Count)
}

func TestAcceptanceAgentHookSeesTheWholeUnit(t *testing.T) { // US-89
	files := withFiles(goSplitType, map[string]string{
		"pkg/a.go": "package pkg\n\ntype T struct{ n int }\n\nfunc (t T) A() int {\n" +
			"\tif t.n > 0 {\n\t\treturn 1\n\t} else if t.n > 1 {\n\t\treturn 2\n\t} else {\n\t\treturn 3\n\t}\n}\n",
	})
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo, limit: 4}, files)
	_, stderr, code := runCddIn(t, dir, claudeEvent(t, dir, "pkg/b.go"), "check", "--agent", "claude")
	assert.Equal(t, 2, code, "T is 3 branches + 1 loop + 1 coupling = 5 > 4; stderr: %s", stderr)
	assert.Contains(t, stderr, "T")
}

// initConfig runs `cdd init` for languages in a project made of files and
// returns the written config as a generic YAML map.
func initConfig(t *testing.T, languages string, files map[string]string) map[string]any {
	t.Helper()
	dir := t.TempDir()
	for rel, src := range files {
		writeFixtureFile(t, dir, rel, src)
	}
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--force", "--languages", languages)
	require.Equal(t, 0, code, "stderr: %s", stderr)
	data, err := os.ReadFile(filepath.Join(dir, "cdd.config.yaml"))
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(data, &doc))
	return doc
}

// at walks doc along keys.
func at(t *testing.T, doc any, keys ...string) any {
	t.Helper()
	for _, k := range keys {
		m, ok := doc.(map[string]any)
		require.True(t, ok, "no map at %q", k)
		doc = m[k]
	}
	return doc
}

func TestAcceptanceInitWritesTheTypeScriptTemplate(t *testing.T) { // US-72, US-75
	doc := initConfig(t, "typescript", map[string]string{"src/a.ts": "export const a = 1;\n"})
	assert.Equal(t, 2, at(t, doc, "version"))
	assert.Equal(t, "file", at(t, doc, "units", "typescript"))
	assert.Equal(t, 7, at(t, doc, "icp-limits", "typescript", ".*"))
	assert.Equal(t, 10, at(t, doc, "test-icp-limits", "typescript", ".*"))
	items := at(t, doc, "items", "typescript", ".*")
	assert.Equal(t, 0, at(t, items, "optional_chaining"))
	assert.Equal(t, "production", at(t, items, "function_argument", "applies_to"))
	assert.Nil(t, at(t, items, "framework_coupling"), "framework types are off by default")
	assert.Contains(t, at(t, doc, "tests"), "**/__tests__/**")
	assert.Contains(t, at(t, doc, "exclude"), "**/generated/**")
}

func TestAcceptanceInitWritesTheJavaGoAndKotlinTemplates(t *testing.T) { // US-72, US-73, US-74, US-59
	java := initConfig(t, "java", map[string]string{javaDir + "A.java": "package com.acme.app;\nclass A {}\n"})
	assert.Equal(t, "type", at(t, java, "units", "java"))
	assert.Contains(t, at(t, java, "exclude"), "**/src/main/java/**/dto/**")
	assert.Equal(t, 1, at(t, java, "items", "java", ".*", "nested_loop"))

	golang := initConfig(
		t,
		"go",
		map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "a.go": "package m\n"},
	)
	assert.Equal(t, 1, at(t, golang, "items", "go", ".*", "error_check"))
	assert.Contains(t, at(t, golang, "exclude"), "**/vendor/**")
	assert.Contains(t, at(t, golang, "tests"), "**/*_test.go")

	kotlin := initConfig(t, "kotlin", map[string]string{kotlinDir + "A.kt": "package com.acme.app\n\nclass A\n"})
	assert.Contains(t, at(t, kotlin, "tests"), "**/src/test/**", "Kotlin borrows the Java test globs")
	assert.Equal(t, 10, at(t, kotlin, "test-icp-limits", "kotlin", ".*"))
	assert.Equal(t, kotlinDefaultsFrom(t, java), at(t, kotlin, "items", "kotlin", ".*"))
}

// kotlinDefaultsFrom is what Kotlin's default items must be, given the Java
// config: the Java items without the ternary Kotlin lacks, plus `?.` and `?:`
// at 0 points.
func kotlinDefaultsFrom(t *testing.T, java any) map[string]any {
	t.Helper()
	want := map[string]any{"optional_chaining": 0}
	maps.Copy(want, at(t, java, "items", "java", ".*").(map[string]any))
	delete(want, "conditional_expression")
	return want
}

func TestAcceptanceInitConfigMeasuresItsOwnProject(t *testing.T) { // US-72
	dir := t.TempDir()
	writeFixtureFile(t, dir, "src/a.ts", fourBranches)
	_, stderr, code := runCdd(t, dir, "init", "--yes", "--force", "--languages", "typescript")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	run := checkJSON(t, dir)
	assert.Equal(t, 4, run.unit(t, "src/a.ts").count("conditional_branch"))
}
