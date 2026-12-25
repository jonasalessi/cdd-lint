package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

// goAppDir is where the Go fixtures put their sources, one package below the
// module root the way a Go project lays itself out.
const goAppDir = "internal/app/"

// goTestConfig is the Go template: limit 7, test limit 10, the test
// glob and the ignore list.
var goTestConfig = acceptanceConfig{
	lang:      acceptanceGo,
	limit:     7,
	testLimit: 10,
	tests:     []string{"**/*_test.go"},
	exclude:   []string{"**/vendor/**", "**/*.pb.go", "**/*_gen.go"},
}

// cleanGoSource is one struct of 1 ICP: well inside the limit.
const cleanGoSource = `package app

type Greeter struct{}

func (Greeter) Greet(name string) string {
	if name != "" {
		return "hi " + name
	}
	return "hi"
}
`

// overLimitGoSource is one struct of 12 ICPs, six branches and six logical
// operators, against the limit of 7.
const overLimitGoSource = `package app

type OrderService struct{}

func (OrderService) Price(a, b, c int) int {
	if a > 0 && b > 0 {
		return a + b
	}
	if a > 1 && b > 1 {
		return a - b
	}
	if a > 2 && b > 2 {
		return a * b
	}
	if a > 3 && b > 3 {
		return a / b
	}
	if a > 4 && b > 4 {
		return a + c
	}
	if a > 5 && b > 5 {
		return b + c
	}
	return 0
}
`

// couplingGoSource names one type of another package of the module and one
// type of the standard library: only the first is contextual coupling.
const couplingGoSource = `package app

import (
	"time"

	"example.com/m/shared"
)

type Invoice struct {
	Amount shared.Money
	At     time.Time
}
`

// goProject writes a Go project with the template configuration and files.
func goProject(t *testing.T, files map[string]string) string {
	t.Helper()
	return acceptanceProject(t, goTestConfig, files)
}

// TestCheckGoCleanProject: exit 0 and the unit listed with --all.
func TestCheckGoCleanProject(t *testing.T) {
	dir := goProject(t, map[string]string{goAppDir + "greeter.go": cleanGoSource})

	run := checkJSON(t, dir)

	require.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	u := run.unit(t, "Greeter")
	assert.Equal(t, "struct", u.Kind)
	assert.Equal(t, 1, u.Total)
	assert.Equal(t, 3, u.Line)
	assert.Empty(t, run.stderr)
}

// TestCheckGoOverLimitUnitBlocks: exit 1 naming the unit and its breakdown.
func TestCheckGoOverLimitUnitBlocks(t *testing.T) {
	dir := goProject(t, map[string]string{goAppDir + "order_service.go": overLimitGoSource})

	run := checkJSON(t, dir)

	assert.Equal(t, 1, run.code)
	u := run.unit(t, "OrderService")
	assert.Equal(t, 12, u.Total)
	assert.Equal(t, 7, u.Limit)
	assert.Equal(t, 6, u.count("conditional_branch"))
	assert.Equal(t, 6, u.count("logical_operator"))
}

// TestCheckGoOtherFormats: xml and markdown render and name the unit.
func TestCheckGoOtherFormats(t *testing.T) {
	for _, format := range []string{"xml", "markdown"} {
		t.Run(format, func(t *testing.T) {
			dir := goProject(t, map[string]string{goAppDir + "order_service.go": overLimitGoSource})

			stdout, stderr, code := runCdd(t, dir, "check", "--format", format)
			assert.Equal(t, 1, code, "stderr: %s", stderr)
			assert.Contains(t, stdout, "OrderService")
		})
	}
}

// TestCheckGoCouplingIsOneModuleType: the module type counts once, at its
// first reference; the standard-library type does not count.
func TestCheckGoCouplingIsOneModuleType(t *testing.T) {
	dir := goProject(t, map[string]string{
		goAppDir + "invoice.go": couplingGoSource,
		"shared/money.go":       "package shared\n\ntype Money struct{}\n",
	})

	run := checkJSON(t, dir)

	require.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	u := run.unit(t, "Invoice")
	assert.Equal(t, 1, u.count("contextual_coupling"))
	occurrences := u.occurrencesOf("contextual_coupling")
	require.Len(t, occurrences, 1)
	assert.Equal(t, 10, occurrences[0].Line)
}

// TestCheckGoMeasuresTestsAndExcludesVendor: a _test.go file is a test unit
// with the test limit, and a vendored file is not in the report.
func TestCheckGoMeasuresTestsAndExcludesVendor(t *testing.T) {
	dir := goProject(t, map[string]string{
		goAppDir + "greeter.go": cleanGoSource,
		goAppDir + "greeter_test.go": strings.ReplaceAll(
			strings.ReplaceAll(overLimitGoSource, "OrderService", "GreeterFixture"), " && b > 5", ""),
		"vendor/example.com/dep/dep.go": strings.ReplaceAll(overLimitGoSource, "OrderService", "Vendored"),
	})

	run := checkJSON(t, dir)

	require.Equal(t, 1, run.code, "the test unit is over its limit: stderr: %s", run.stderr)
	fixture := run.unit(t, "GreeterFixture")
	assert.Equal(t, "test", fixture.Side)
	assert.Equal(t, 10, fixture.Limit)
	assert.Equal(t, 11, fixture.Total)
	assert.False(t, run.hasUnit("Vendored"))
}

// TestCheckGoPathNarrowsTheRun: only the units of the named file are
// reported.
func TestCheckGoPathNarrowsTheRun(t *testing.T) {
	dir := goProject(t, map[string]string{
		goAppDir + "ledger.go":        strings.ReplaceAll(cleanGoSource, "Greeter", "Ledger"),
		goAppDir + "order_service.go": overLimitGoSource,
	})

	run := checkJSON(t, dir, filepath.FromSlash(goAppDir+"ledger.go"))

	require.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.True(t, run.hasUnit("Ledger"))
	assert.False(t, run.hasUnit("OrderService"))
}

// TestCheckGoSyntaxErrorIsAWarning: the broken file is reported as a warning,
// the others are analyzed, and the exit code does not change.
func TestCheckGoSyntaxErrorIsAWarning(t *testing.T) {
	dir := goProject(t, map[string]string{
		goAppDir + "greeter.go": cleanGoSource,
		goAppDir + "broken.go":  "package app\n\nfunc f( {\n",
	})

	stdout, stderr, code := runCdd(t, dir, "check", "--all")

	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stdout, goAppDir+"broken.go: syntax error at ")
	assert.Contains(t, stdout, "Greeter")
}

// TestCheckGoSkipsGeneratedFiles: a file carrying the Code-generated header
// is absent from the report, with no warning and no effect on the exit code.
func TestCheckGoSkipsGeneratedFiles(t *testing.T) {
	dir := goProject(t, map[string]string{
		goAppDir + "greeter.go": cleanGoSource,
		goAppDir + "message.go": "// Code generated by protoc-gen-go. DO NOT EDIT.\n\n" + overLimitGoSource,
	})

	run := checkJSON(t, dir)

	require.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.False(t, run.hasUnit("OrderService"))
	assert.Empty(t, run.report.Warnings)
}

// TestCheckGoTimeoutReportsPartially: the Go analyzer honors the deadline
// through its ctx.Err() check.
func TestCheckGoTimeoutReportsPartially(t *testing.T) {
	testenv.SkipOnWindows(t, coarseTimer)
	files := map[string]string{}
	for _, name := range []string{"a", "b", "c", "d"} {
		files[goAppDir+name+".go"] = strings.ReplaceAll(cleanGoSource, "Greeter", strings.ToUpper(name))
	}
	dir := goProject(t, files)
	editConfig(t, dir, "\ntimeout: 30s\n", "\ntimeout: 1ns\n")

	stdout, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 2, code)
	assert.Contains(t, stdout, "partial=true")
	assert.Contains(t, stderr, "timeout")
}

// genericMethodGoSource declares a method with its own type parameter, which
// go/parser accepts only from Go 1.27.
const genericMethodGoSource = `package app

type Picker struct{}

func (Picker) First[T any](items []T, fallback T) T {
	if len(items) > 0 {
		return items[0]
	}
	return fallback
}
`

func TestCheckGoGenericMethodIsMeasured(t *testing.T) {
	dir := goProject(t, map[string]string{goAppDir + "picker.go": genericMethodGoSource})

	run := checkJSON(t, dir)

	require.Equal(t, 0, run.code, "stderr: %s", run.stderr)
	assert.Equal(t, 1, run.unit(t, "Picker").count("conditional_branch"))
	assert.Empty(t, run.stderr)
}

const generatedGoPrefix = "// Code generated by tool. DO NOT EDIT.\n\npackage app\n\ntype Generated struct{}\n"

// TestCheckGoSkipsOversizedGeneratedFiles: a generated Go file larger than
// 16 MiB is passed over in full, narrowed and staged runs without failing
// the run or emitting warnings.
func TestCheckGoSkipsOversizedGeneratedFiles(t *testing.T) {
	dir := goProject(t, map[string]string{goAppDir + "greeter.go": cleanGoSource})
	writePastTheCap(t, dir, goAppDir+"assets.go", generatedGoPrefix)

	full := checkJSON(t, dir)
	require.Equal(t, 0, full.code, "full run stderr: %s", full.stderr)
	assert.True(t, full.hasUnit("Greeter"))
	assert.False(t, full.hasUnit("Generated"))
	assert.Empty(t, full.report.Warnings)

	sibling := checkJSON(t, dir, filepath.FromSlash(goAppDir+"greeter.go"))
	require.Equal(t, 0, sibling.code, "sibling run stderr: %s", sibling.stderr)
	assert.True(t, sibling.hasUnit("Greeter"))
	assert.Empty(t, sibling.report.Warnings)

	direct := checkJSON(t, dir, filepath.FromSlash(goAppDir+"assets.go"))
	require.Equal(t, 0, direct.code, "direct run stderr: %s", direct.stderr)
	assert.Empty(t, direct.report.units())
	assert.Empty(t, direct.report.Warnings)
}

// TestCheckGoStagedSkipsOversizedGeneratedFile: staging a sibling file in a
// repo with an unstaged oversized generated Go file succeeds and measures
// the staged file.
func TestCheckGoStagedSkipsOversizedGeneratedFile(t *testing.T) {
	dir := goProject(t, map[string]string{goAppDir + "greeter.go": cleanGoSource})
	initRepo(t, dir)
	stage(t, dir, ".")
	gitRun(t, dir, "commit", "-q", "-m", "base")
	writePastTheCap(t, dir, goAppDir+"assets.go", generatedGoPrefix)
	writeFixtureFile(t, dir, goAppDir+"greeter.go", strings.ReplaceAll(cleanGoSource, "Greeter", "StagedGreeter"))
	stage(t, dir, goAppDir+"greeter.go")

	stdout, stderr, code := runCdd(t, dir, "check", "--staged", "--all")

	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, stdout, "cdd check: PASS violations=0 at_limit=0 units=1")
	assert.Contains(t, stdout, "StagedGreeter")
}

// TestCheckGoOversizedNonGeneratedFileFails: an oversized Go file without a
// generated header before its package clause still fails the run.
func TestCheckGoOversizedNonGeneratedFileFails(t *testing.T) {
	cases := map[string]string{
		"non-generated":        "package app\n\ntype Huge struct{}\n",
		"marker after package": "package app\n\n// Code generated by tool. DO NOT EDIT.\n\ntype Huge struct{}\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			dir := goProject(t, map[string]string{goAppDir + "greeter.go": cleanGoSource})
			writePastTheCap(t, dir, goAppDir+"huge.go", content)

			_, stderr, code := runCdd(t, dir, "check")

			assert.Equal(t, 1, code)
			assert.Contains(t, stderr, "huge.go")
			assert.Contains(t, stderr, "larger than 16 MiB")
		})
	}
}
