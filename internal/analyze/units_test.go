package analyze

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// orderKey is the key of the synthetic type Order in package p.
var orderKey = UnitKey{Scope: "p", Name: "Order"}

// orderFacts declares Order in order.alpha and gives it members in
// order_more.alpha.
func orderFacts() map[string]Facts {
	return map[string]Facts{
		"order.alpha":      {Declarations: []Declaration{{Scope: "p", Name: "Order", Kind: DeclType}}},
		"order_more.alpha": {MemberOwners: []UnitKey{orderKey}},
	}
}

// orderResults is Order with one branch in each of its two files.
func orderResults() map[string]FileResult {
	owner := Unit{Name: "Order", Kind: kindClass, Line: 3, Col: 1, Key: orderKey,
		Occurrences: []Occurrence{{Item: config.ItemConditionalBranch, Line: 4, Count: 1}}}
	member := Unit{Name: "Order", Kind: kindClass, Line: 1, Col: 1, AttachTo: &orderKey,
		Occurrences: []Occurrence{{Item: config.ItemConditionalBranch, Line: 2, Count: 1}}}
	return map[string]FileResult{
		"order.alpha":      {Units: []Unit{owner}},
		"order_more.alpha": {Units: []Unit{member}},
	}
}

func orderLanguage() *fakeLanguage {
	return &fakeLanguage{id: langAlpha, ext: ".alpha", facts: orderFacts(), results: orderResults()}
}

func TestOutsideTypesNameNamesTheFile(t *testing.T) {
	assert.Equal(t, "src/order.alpha (outside types)", OutsideTypesName("src/order.alpha"))
}

func TestRunAttachesAMemberFragmentToItsOwnerAcrossFiles(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b"})

	got, err := run(t, root, testConfig(langAlpha), orderLanguage())

	require.NoError(t, err)
	require.Equal(t, []string{"order.alpha"}, paths(got.Files), "the unit is listed under its declaration file")
	unit := got.Files[0].Units[0]
	assert.Equal(t, []string{"order.alpha", "order_more.alpha"}, unit.Files)
	assert.Equal(t, 2, unit.Total, "one branch in each file")
	require.Len(t, unit.Occurrences, 2)
	assert.Equal(t, "order.alpha", unit.Occurrences[0].Path, "the declaration file comes first")
	assert.Equal(t, "order_more.alpha", unit.Occurrences[1].Path)
}

func TestRunPromotesAFragmentWhoseOwnerIsMissing(t *testing.T) {
	root := writeTree(t, map[string]string{"order_more.alpha": "b"})
	alpha := orderLanguage()

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount(), "the code still counts")
	assert.Equal(t, "Order", got.Files[0].Units[0].Name)
}

func TestRunNarrowedToAMemberFileCountsTheUnitWhole(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b", "other.alpha": "c"})
	alpha := orderLanguage()

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"order_more.alpha"}, alpha)

	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount(), "only the unit with code in scope")
	assert.Equal(t, 2, got.Files[0].Units[0].Total, "counted whole")
	assert.Equal(t, []string{"order.alpha", "order_more.alpha"}, alpha.fullPaths(),
		"the owner file is collected fully, other.alpha for its declarations only")
	assert.Equal(t, []string{"order.alpha", "order_more.alpha", "other.alpha"}, alpha.paths())
}

func TestRunNarrowedReportsAnOwnerFileThatFailsToCollect(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b"})
	alpha := orderLanguage()
	alpha.fullErrs = map[string]error{"order.alpha": errors.New("parser exploded")}

	_, err := runPaths(t, root, testConfig(langAlpha), []string{"order_more.alpha"}, alpha)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "analyze order.alpha: parser exploded")
}

func TestRunNarrowedToTheOwnerFileCollectsItsMemberFiles(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b"})
	alpha := orderLanguage()

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"order.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, 2, got.Files[0].Units[0].Total)
	assert.Equal(t, []string{"order.alpha", "order_more.alpha"}, alpha.fullPaths())
}

func TestRunBuildsTheProjectTableFromEveryClaimedFile(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b", "skip.alpha": "c"})
	cfg := testConfig(langAlpha)
	cfg.Exclude = []string{"skip.alpha"}
	alpha := orderLanguage()
	alpha.facts["skip.alpha"] = Facts{Declarations: []Declaration{{Scope: "p", Name: "Hidden", Kind: DeclType}}}

	_, err := runPaths(t, root, cfg, []string{"order_more.alpha"}, alpha)

	require.NoError(t, err)
	table := alpha.contexts[0].Table
	assert.Equal(t, []Declaration{{Scope: "p", Name: "Order", Kind: DeclType, File: "order.alpha"}},
		table.Lookup("p", "Order"))
	assert.Equal(t, []Declaration{{Scope: "p", Name: "Hidden", Kind: DeclType, File: "skip.alpha"}},
		table.Lookup("p", "Hidden"), "an excluded file is part of the project")
	assert.True(t, table.HasScope("p"))
	assert.False(t, table.HasScope("q"))
	assert.Len(t, table.InScope("p"), 2)
}

func TestRunQualifiesTwoTypesThatShareAName(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	keyA, keyB := UnitKey{Scope: "a", Name: "Order"}, UnitKey{Scope: "b", Name: "Order"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha",
		facts: map[string]Facts{
			"a.alpha": {Declarations: []Declaration{{Scope: "a", Name: "Order", Kind: DeclType}}},
			"b.alpha": {Declarations: []Declaration{{Scope: "b", Name: "Order", Kind: DeclType}}},
		},
		results: map[string]FileResult{
			"a.alpha": {Units: []Unit{{Name: "Order", Kind: kindClass, Key: keyA}}},
			"b.alpha": {Units: []Unit{{Name: "Order", Kind: kindClass, Key: keyB}}},
		}}

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"a.alpha"}, alpha)

	require.NoError(t, err)
	assert.Equal(t, "a.Order", got.Files[0].Units[0].Name, "qualified even when b.alpha is out of scope")
}

func TestRunGivesTheResolveContextTheUnitModeAndSides(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.Units[langAlpha] = config.UnitFile
	cfg.Tests = []string{"**/*_test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	_, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	rc := alpha.contexts[0]
	assert.Equal(t, config.UnitFile, rc.Mode)
	assert.Equal(t, config.SideTest, rc.SideOf("x/a_test.alpha"))
	assert.Equal(t, config.SideProduction, rc.SideOf("x/a.alpha"))
}

func TestRunWarnsAboutANestedConfigurationFile(t *testing.T) {
	root := writeTree(t, map[string]string{
		"a.alpha":                        "a",
		"cdd.config.yaml":                "root",
		"sub/cdd.config.yaml":            "nested",
		"gen/cdd.config.yaml":            "excluded",
		"node_modules/x/cdd.config.yaml": "skipped",
	})
	cfg := testConfig(langAlpha)
	cfg.Exclude = []string{"gen/**"}

	got, err := run(t, root, cfg, &fakeLanguage{id: langAlpha, ext: ".alpha"})

	require.NoError(t, err)
	require.Len(t, got.Warnings, 1)
	assert.Contains(t, got.Warnings[0], "sub/cdd.config.yaml is ignored")
	assert.Contains(t, got.Warnings[0], "--config")
}
