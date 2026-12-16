package typescript

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The tests run the pipeline on a small project with every TypeScript item
// at 1 point, and assert on the units and the uncovered list it reports.

// tsconfigWithAlias maps @app/* onto src/*.
const tsconfigWithAlias = `{"compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`

// run is one finished analysis.
type run struct {
	result analyze.RunResult
}

// measure runs the pipeline over files with the given unit mode.
func measure(t *testing.T, mode config.UnitMode, files map[string]string) run {
	t.Helper()
	return measureWith(t, configYAML(mode), files)
}

// measureWith runs the pipeline over files with the configuration yaml. A
// tsconfig.json among files replaces the one that maps @app/*.
func measureWith(t *testing.T, yaml string, files map[string]string) run {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "tsconfig.json", tsconfigWithAlias)
	for rel, src := range files {
		write(t, dir, rel, src)
	}
	cfg, err := config.Parse(strings.NewReader(yaml))
	require.NoError(t, err)
	lang := analyze.Language{Spec: Spec(), NewAnalyzer: NewAnalyzer, NewRun: NewRun}
	res, err := analyze.Run(t.Context(), analyze.Request{Root: dir, Config: cfg, Languages: []analyze.Language{lang}})
	require.NoError(t, err)
	return run{result: res}
}

// measureFile is measure on one file, src/a.ts, in file mode.
func measureFile(t *testing.T, src string) analyze.UnitReport {
	t.Helper()
	return measure(t, config.UnitFile, map[string]string{"src/a.ts": src}).unit(t, "src/a.ts")
}

// write creates dir/rel with content.
func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
}

// configYAML is a version 2 configuration with every TypeScript item at 1.
func configYAML(mode config.UnitMode) string {
	var b strings.Builder
	fmt.Fprintf(&b, "version: 2\nproject_type: greenfield\nunits:\n  typescript: %s\n", mode)
	b.WriteString("items:\n  typescript:\n    \".*\":\n")
	for _, id := range Spec().Items {
		fmt.Fprintf(&b, "      %s: 1\n", id)
	}
	b.WriteString("icp-limits:\n  typescript:\n    \".*\": 100\n")
	b.WriteString("enforcement: {block_on_ci: true, legacy_mode: strict_all}\ntimeout: 30s\n")
	b.WriteString("reporter: {format: console, outputFile: null}\n")
	b.WriteString("internal_coupling: {auto_detect: true, packages: []}\ninclude: []\nexclude: []\n")
	return b.String()
}

// unit returns the unit with the given name, failing when it is absent.
func (r run) unit(t *testing.T, name string) analyze.UnitReport {
	t.Helper()
	for _, f := range r.result.Files {
		for _, u := range f.Units {
			if u.Name == name {
				return u
			}
		}
	}
	t.Fatalf("no unit named %q in %v", name, r.unitNames())
	return analyze.UnitReport{}
}

// hasUnit reports whether a unit with the given name was reported.
func (r run) hasUnit(name string) bool {
	return slices.Contains(r.unitNames(), name)
}

// unitNames lists every reported unit, for failure messages.
func (r run) unitNames() []string {
	var out []string
	for _, f := range r.result.Files {
		for _, u := range f.Units {
			out = append(out, u.Name)
		}
	}
	return out
}

// uncovered returns the uncovered entry of construct.
func (r run) uncovered(construct config.ConstructID) (analyze.Uncovered, bool) {
	for _, u := range r.result.Uncovered {
		if u.Construct == construct {
			return u, true
		}
	}
	return analyze.Uncovered{}, false
}

// count returns the occurrences of item in u.
func count(u analyze.UnitReport, item config.ItemID) int {
	for _, s := range u.Items {
		if s.Item == item {
			return s.Count
		}
	}
	return 0
}

// occurrencesOf returns the occurrences of item in u.
func occurrencesOf(u analyze.UnitReport, item config.ItemID) []analyze.OccurrenceReport {
	var out []analyze.OccurrenceReport
	for _, o := range u.Occurrences {
		if o.Item == item {
			out = append(out, o)
		}
	}
	return out
}

// outsideTypes is the name of the outside-types unit of path.
func outsideTypes(path string) string {
	return path + outsideTypesSuffix
}
