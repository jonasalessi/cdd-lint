package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

func TestAcceptanceSourceOverTheSizeCapFailsTheRun(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts":   "export const a = 1;\n",
		"src/big.ts": "",
	})
	require.NoError(t, os.Truncate(filepath.Join(dir, "src", "big.ts"), regularfile.MaxSize+1))

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "big.ts")
	assert.Contains(t, stderr, "larger than 16 MiB")
}

func TestAcceptanceConfigOverTheSizeCapIsRefused(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", "")
	require.NoError(t, os.Truncate(filepath.Join(dir, "cdd.config.yaml"), regularfile.MaxSize+1))

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "larger than 16 MiB")
}

// writePastTheCap writes content into dir/rel, followed by spaces up to one
// byte past regularfile.MaxSize, so the file still parses.
func writePastTheCap(t *testing.T, dir, rel, content string) {
	t.Helper()
	writeFixtureFile(t, dir, rel, content+strings.Repeat(" ", regularfile.MaxSize+1-len(content)))
}

func TestAcceptanceTSConfigOverTheSizeCapFailsTheRun(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS, unit: "file"}, map[string]string{
		"src/a.ts": "export const a = 1;\n",
	})
	writePastTheCap(t, dir, "tsconfig.json", `{"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`)

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "tsconfig.json")
	assert.Contains(t, stderr, "larger than 16 MiB")
}

// tsconfigExtendingABigBase is a project whose tsconfig.json extends a file
// past the size cap that maps #models/*.
func tsconfigExtendingABigBase(t *testing.T, dir string) {
	t.Helper()
	writeFixtureFile(t, dir, "tsconfig.json", `{"extends": "./config/tsconfig.base"}`)
	base := `{"compilerOptions": {"paths": {"#models/*": ["../src/models/*"]}}}`
	writePastTheCap(t, dir, "config/tsconfig.base.json", base)
}

func TestAcceptanceTSConfigExtendsOverTheSizeCapAddsNothing(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceTS}, withFiles(tsModels, map[string]string{
		"src/a.ts": "import { Order } from \"#models/order\";\nexport function f(o: Order) { return o; }\n",
	}))
	tsconfigExtendingABigBase(t, dir)

	run := checkJSON(t, dir)

	assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.Equal(t, 0, run.unit(t, outsideTypes("src/a.ts")).count("contextual_coupling"))
}

func TestInitTSConfigOverTheSizeCapFails(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "src/a.ts", "export const a = 1;\n")
	writePastTheCap(t, dir, "tsconfig.json", `{"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`)

	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "typescript")

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "larger than 16 MiB")
}

func TestInitTSConfigExtendsOverTheSizeCapAddsNoPackage(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "src/a.ts", "export const a = 1;\n")
	tsconfigExtendingABigBase(t, dir)

	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "typescript")

	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Empty(t, loadConfig(t, dir).InternalCoupling.Packages)
}

func TestAcceptanceRootGoModOverTheSizeCapIsIgnored(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"a.go": "package main\n\ntype T struct{}\n",
	})
	writePastTheCap(t, dir, "go.mod", "module example.com/m\n")

	run := checkJSON(t, dir)

	assert.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.True(t, run.hasUnit("T"))
}

func TestInitRootGoModOverTheSizeCapAddsNoPackage(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "a.go", "package main\n\ntype T struct{}\n")
	writePastTheCap(t, dir, "go.mod", "module example.com/m\n")

	_, stderr, code := runCdd(t, dir, "init", "--yes", "--languages", "go")

	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Empty(t, loadConfig(t, dir).InternalCoupling.Packages)
}
