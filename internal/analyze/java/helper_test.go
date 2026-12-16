package java

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// inlinePath is the file name every inline source is read as.
const inlinePath = "src/Inline.java"

// newTestAnalyzer returns an analyzer that is closed when the test ends.
func newTestAnalyzer(t *testing.T) analyze.Analyzer {
	t.Helper()
	a := NewAnalyzer(analyze.Options{InternalPrefixes: []string{"com.acme"}})
	closer, ok := a.(io.Closer)
	require.True(t, ok, "the analyzer must implement io.Closer")
	t.Cleanup(func() { require.NoError(t, closer.Close()) })
	return a
}

// collect runs a full Collect of src.
func collect(t *testing.T, a analyze.Analyzer, src string) analyze.Facts {
	t.Helper()
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: inlinePath, Src: []byte(src), Full: true})
	require.NoError(t, err)
	return facts
}

// measureIn collects and resolves src in mode, with no project table: the
// rules that need no table are what these tests pin.
func measureIn(t *testing.T, mode config.UnitMode, src string) analyze.FileResult {
	t.Helper()
	a := newTestAnalyzer(t)
	facts := collect(t, a, src)
	require.Empty(t, facts.Warnings, "inline source must parse:\n%s", src)
	return resolve(t, a, facts, mode)
}

// resolve resolves facts in mode with no project table.
func resolve(t *testing.T, a analyze.Analyzer, facts analyze.Facts, mode config.UnitMode) analyze.FileResult {
	t.Helper()
	res, err := a.Resolve(t.Context(), facts, analyze.ResolveContext{Mode: mode})
	require.NoError(t, err)
	return res
}

// measure is measureIn with one unit per type.
func measure(t *testing.T, src string) analyze.FileResult {
	t.Helper()
	return measureIn(t, config.UnitType, src)
}

// unitNamed returns the unit with the given name, failing when it is absent.
func unitNamed(t *testing.T, res analyze.FileResult, name string) analyze.Unit {
	t.Helper()
	for _, u := range res.Units {
		if u.Name == name {
			return u
		}
	}
	t.Fatalf("no unit named %q in %+v", name, res.Units)
	return analyze.Unit{}
}

// inClass measures body as the members of the class Sample.
func inClass(t *testing.T, body string) analyze.Unit {
	t.Helper()
	return unitNamed(t, measure(t, "class Sample {\n"+body+"\n}\n"), "Sample")
}

// count sums the occurrences of item in u.
func count(u analyze.Unit, item config.ItemID) int {
	n := 0
	for _, o := range u.Occurrences {
		if o.Item == item {
			n += o.Count
		}
	}
	return n
}

// sighted counts the sightings of construct in res.
func sighted(res analyze.FileResult, construct config.ConstructID) int {
	n := 0
	for _, s := range res.Sightings {
		if s.Construct == construct {
			n++
		}
	}
	return n
}
