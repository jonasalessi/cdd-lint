package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// twinKey is the key of the synthetic type T in package p, declared in two
// files behind build tags.
var twinKey = UnitKey{Scope: "p", Name: "T"}

// twinFiles are T declared in t_darwin.alpha and t_linux.alpha, a method of
// T in t.alpha, and an unrelated file.
var twinFiles = map[string]string{"t_darwin.alpha": "d", "t_linux.alpha": "l", "t.alpha": "m", "other.alpha": "o"}

// twinLanguage reports T with one branch in each of its three files.
func twinLanguage() *fakeLanguage {
	declared := Facts{Declarations: []Declaration{{Scope: "p", Name: "T", Kind: DeclType}}}
	return &fakeLanguage{id: langAlpha, ext: ".alpha",
		facts: map[string]Facts{
			"t_darwin.alpha": declared,
			"t_linux.alpha":  declared,
			"t.alpha":        {MemberOwners: []UnitKey{twinKey}},
		},
		results: map[string]FileResult{
			"t_darwin.alpha": {Units: []Unit{twinUnit(3, nil)}},
			"t_linux.alpha":  {Units: []Unit{twinUnit(5, nil)}},
			"t.alpha":        {Units: []Unit{twinUnit(1, &twinKey)}},
		}}
}

// twinUnit is T, or a fragment of it, declared at line with one branch.
func twinUnit(line int, attachTo *UnitKey) Unit {
	u := Unit{Name: "T", Kind: kindClass, Line: line, Col: 1, AttachTo: attachTo,
		Occurrences: []Occurrence{{Item: config.ItemConditionalBranch, Line: line + 1, Count: 1}}}
	if attachTo == nil {
		u.Key = twinKey
	}
	return u
}

func TestRunMergesTypeUnitsThatShareAKey(t *testing.T) {
	root := writeTree(t, twinFiles)

	got, err := run(t, root, testConfig(langAlpha), twinLanguage())

	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount(), "the two declarations of T are one unit")
	require.Equal(t, []string{"t_darwin.alpha"}, paths(got.Files), "the first declaration file owns it")
	unit := got.Files[0].Units[0]
	assert.Equal(t, []string{"t_darwin.alpha", "t_linux.alpha", "t.alpha"}, unit.Files)
	assert.Equal(t, 3, unit.Total, "one branch in each file")
	assert.Equal(t, 3, unit.Line, "the owner's declaration")
}

func TestRunNarrowedToATwinCountsTheMergedUnitWhole(t *testing.T) {
	root := writeTree(t, twinFiles)
	alpha := twinLanguage()

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"t_linux.alpha"}, alpha)

	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount())
	assert.Equal(t, []string{"t_darwin.alpha"}, paths(got.Files), "named like the full run names it")
	assert.Equal(t, 3, got.Files[0].Units[0].Total)
	assert.Equal(t, []string{"t.alpha", "t_darwin.alpha", "t_linux.alpha"}, alpha.fullPaths(),
		"the other twin and the member file are collected fully, other.alpha is not")
}

func TestRunKeepsTypesThatShareAKeyInTwoDirectoriesApart(t *testing.T) {
	root := writeTree(t, map[string]string{"app/t.alpha": "a", "lib/t.alpha": "b"})
	declared := Facts{Declarations: []Declaration{{Scope: "p", Name: "T", Kind: DeclType}}}
	alpha := &fakeLanguage{
		id:    langAlpha,
		ext:   ".alpha",
		facts: map[string]Facts{"app/t.alpha": declared, "lib/t.alpha": declared},
		results: map[string]FileResult{
			"app/t.alpha": {Units: []Unit{twinUnit(3, nil)}},
			"lib/t.alpha": {Units: []Unit{twinUnit(5, nil)}},
		},
	}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, 2, got.UnitCount(), "one class in two modules is two units")
}
