package golang

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// testModule is the module path of every test project.
const testModule = "example.com/m"

// goMod is the manifest of every test project.
const goMod = "module " + testModule + "\n\ngo 1.23\n"

// option edits the configuration of one test run.
type option func(*config.Config)

// runGo lays out files beside a go.mod and runs the pipeline over them with
// the Go language only: every Go item at 1 point, a limit no unit reaches,
// and `**/*_test.go` as the test glob.
func runGo(t *testing.T, files map[string]string, opts ...option) analyze.RunResult {
	t.Helper()
	return runGoOn(t, files, nil, opts...)
}

// runGoOn is runGo narrowed to paths.
func runGoOn(t *testing.T, files map[string]string, paths []string, opts ...option) analyze.RunResult {
	t.Helper()
	root := writeProject(t, files)
	cfg := goConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	res, err := analyze.Run(t.Context(), analyze.Request{
		Root:      root,
		Config:    cfg,
		Languages: []analyze.Language{{Spec: Spec(), NewAnalyzer: NewAnalyzer}},
		Paths:     paths,
	})
	require.NoError(t, err)
	return res
}

// writeProject writes go.mod and files under a fresh directory.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files[goModFile] = goMod
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	}
	return root
}

// goConfig is the configuration every test starts from.
func goConfig() *config.Config {
	lang := Spec().ID
	all := map[config.ItemID]config.ItemSetting{}
	for _, id := range Spec().Items {
		all[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	return &config.Config{
		Version:     config.SchemaVersion,
		ProjectType: config.ProjectGreenfield,
		Units:       map[config.Language]config.UnitMode{lang: config.UnitType},
		Items:       map[config.Language]config.PatternItems{lang: {{Pattern: config.PatternAll, Items: all}}},
		ICPLimits:   map[config.Language]config.PatternLimits{lang: {{Pattern: config.PatternAll, Limit: 100}}},
		Tests:       []string{"**/*_test.go"},
		Enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
		Timeout:     time.Minute,
		Reporter:    config.Reporter{Format: config.FormatConsole},
	}
}

// withoutItem removes one item from the configuration.
func withoutItem(id config.ItemID) option {
	return func(cfg *config.Config) {
		delete(cfg.Items[Spec().ID][0].Items, id)
	}
}

// withPoints sets the points of one item, on both sides.
func withPoints(id config.ItemID, points int) option {
	return func(cfg *config.Config) {
		cfg.Items[Spec().ID][0].Items[id] = config.ItemSetting{Points: points, AppliesTo: config.SideBoth}
	}
}

// withFileUnits makes each file one unit.
func withFileUnits(cfg *config.Config) {
	cfg.Units[Spec().ID] = config.UnitFile
}

// pkg prefixes a body with the package clause of the test package.
func pkg(body string) string {
	return "package app\n\n" + body
}

// unitNamed returns the unit with the given name, failing when it is absent.
func unitNamed(t *testing.T, res analyze.RunResult, name string) analyze.UnitReport {
	t.Helper()
	for _, f := range res.Files {
		for _, u := range f.Units {
			if u.Name == name {
				return u
			}
		}
	}
	t.Fatalf("no unit named %q in %v", name, unitNames(res))
	return analyze.UnitReport{}
}

// unitNames lists the reported units, for failure messages.
func unitNames(res analyze.RunResult) []string {
	var out []string
	for _, f := range res.Files {
		for _, u := range f.Units {
			out = append(out, u.Name)
		}
	}
	return out
}

// countOf returns how many occurrences of item the unit's breakdown holds.
func countOf(u analyze.UnitReport, item config.ItemID) int {
	for _, s := range u.Items {
		if s.Item == item {
			return s.Count
		}
	}
	return 0
}

// requireCounts asserts the count of each item of want on the unit.
func requireCounts(t *testing.T, u analyze.UnitReport, want map[config.ItemID]int) {
	t.Helper()
	got := map[config.ItemID]int{}
	for id := range want {
		got[id] = countOf(u, id)
	}
	require.Equal(t, want, got, "unit %q", u.Name)
}

// uncovered returns the uncovered entry of construct, if the run has one.
func uncovered(res analyze.RunResult, construct config.ConstructID) (analyze.Uncovered, bool) {
	for _, u := range res.Uncovered {
		if u.Construct == construct {
			return u, true
		}
	}
	return analyze.Uncovered{}, false
}

// outsideTypes is the name of the unit of the code outside types of path.
func outsideTypes(path string) string {
	return path + outsideTypesSuffix
}

// typeUnitIn returns the first type unit declared in path, whatever name the
// pipeline gave it.
func typeUnitIn(t *testing.T, res analyze.RunResult, path string) analyze.UnitReport {
	t.Helper()
	for _, f := range res.Files {
		for _, u := range f.Units {
			if f.Path == path && u.Kind != analyze.UnitKindOutsideTypes {
				return u
			}
		}
	}
	t.Fatalf("no type unit in %s: %v", path, unitNames(res))
	return analyze.UnitReport{}
}
