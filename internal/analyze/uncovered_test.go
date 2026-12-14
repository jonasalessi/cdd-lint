package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// coveringSpec lets conditional_branch cover if and else, and
// optional_chaining cover the optional chain.
func coveringSpec() config.LanguageSpec {
	return config.LanguageSpec{Covers: map[config.ItemID][]config.ConstructID{
		config.ItemConditionalBranch: {config.ConstructIf, config.ConstructElse},
		config.ItemOptionalChaining:  {config.ConstructOptionalChain},
	}}
}

func TestRunListsTheConstructsNoConfiguredItemCovers(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	sightings := func(path string, line int) []Sighting {
		return []Sighting{
			{Construct: config.ConstructIf, Path: path, Line: line},
			{Construct: config.ConstructOptionalChain, Path: path, Line: line},
			{Construct: config.ConstructDecorator, Path: path, Line: line},
		}
	}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), results: map[string]FileResult{
		"a.alpha": {Sightings: sightings("a.alpha", 9)},
		"b.alpha": {Sightings: sightings("b.alpha", 3)},
	}}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []Uncovered{
		{Language: langAlpha, Construct: config.ConstructDecorator, Count: 2,
			Example: Location{Path: "a.alpha", Line: 9}, Reason: ReasonNotCovered},
		{Language: langAlpha, Construct: config.ConstructOptionalChain, Count: 2,
			Example: Location{Path: "a.alpha", Line: 9}, Reason: ReasonNotCovered},
	}, got.Uncovered, "if is covered; ?. is not, since optional_chaining is not configured")
}

func TestRunCoversAConstructWhateverTheItemSide(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	cfg := withItems(map[config.ItemID]config.ItemSetting{
		config.ItemOptionalChaining: {Points: 0, AppliesTo: config.SideTest},
	})
	cfg.Tests = []string{"**/*_test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), result: FileResult{
		Sightings: []Sighting{{Construct: config.ConstructOptionalChain, Path: "a.alpha", Line: 1}},
	}}

	got, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	assert.Empty(t, got.Uncovered)
}

func TestRunListsEveryDoubtWithItsQuestion(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	question := "is &&= a logical operator?"
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), result: FileResult{
		Doubts: []Doubt{
			{Construct: config.ConstructLogicalAssignment, Question: question, Path: "a.alpha", Line: 7},
			{Construct: config.ConstructLogicalAssignment, Question: question, Path: "a.alpha", Line: 4},
		},
	}}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []Uncovered{{
		Language: langAlpha, Construct: config.ConstructLogicalAssignment, Count: 2,
		Example: Location{Path: "a.alpha", Line: 4}, Reason: ReasonDoubt, Question: question,
	}}, got.Uncovered)
}

func TestRunListsTheConstructsNoItemCoversBeforeTheDoubts(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	question := "is &&= a logical operator?"
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), result: FileResult{
		Sightings: []Sighting{{Construct: config.ConstructOptionalChain, Path: "a.alpha", Line: 3}},
		Doubts: []Doubt{
			{Construct: config.ConstructLogicalAssignment, Question: question, Path: "a.alpha", Line: 5},
		},
	}}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, []Uncovered{
		{Language: langAlpha, Construct: config.ConstructOptionalChain, Count: 1,
			Example: Location{Path: "a.alpha", Line: 3}, Reason: ReasonNotCovered},
		{Language: langAlpha, Construct: config.ConstructLogicalAssignment, Count: 1,
			Example: Location{Path: "a.alpha", Line: 5}, Reason: ReasonDoubt, Question: question},
	}, got.Uncovered, "the reason ranks before the construct name")
}

func TestRunPlacesASightingWithoutAPathInItsFile(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), result: FileResult{
		Sightings: []Sighting{{Construct: config.ConstructDecorator, Line: 4}},
	}}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	require.Len(t, got.Uncovered, 1)
	assert.Equal(t, Location{Path: "a.alpha", Line: 4}, got.Uncovered[0].Example)
}

func TestRunNarrowedUncoveredCountsOnlyTheUnitsInScope(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), results: map[string]FileResult{
		"a.alpha": {Sightings: []Sighting{{Construct: config.ConstructDecorator, Path: "a.alpha", Line: 1}}},
		"b.alpha": {Sightings: []Sighting{{Construct: config.ConstructDecorator, Path: "b.alpha", Line: 1}}},
	}}

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"b.alpha"}, alpha)

	require.NoError(t, err)
	require.Len(t, got.Uncovered, 1)
	assert.Equal(t, 1, got.Uncovered[0].Count)
	assert.Equal(t, "b.alpha", got.Uncovered[0].Example.Path)
}

// decoratorAt is one decorator sighting at line 1 of path.
func decoratorAt(path string) []Sighting {
	return []Sighting{{Construct: config.ConstructDecorator, Path: path, Line: 1}}
}

// splitOrder is Order declared in order.alpha with a member in
// order_more.alpha, which also holds the unit Other. Each piece sees one
// decorator.
func splitOrder() *fakeLanguage {
	alpha := orderLanguage()
	alpha.spec = coveringSpec()
	owner, member := alpha.results["order.alpha"].Units[0], alpha.results["order_more.alpha"].Units[0]
	owner.Sightings, member.Sightings = decoratorAt("order.alpha"), decoratorAt("order_more.alpha")
	other := Unit{Name: "Other", Kind: kindClass, Line: 5, Col: 1, Sightings: decoratorAt("order_more.alpha")}
	alpha.results["order.alpha"] = FileResult{Units: []Unit{owner}}
	alpha.results["order_more.alpha"] = FileResult{Units: []Unit{member, other}}
	return alpha
}

func TestRunNarrowedUncoveredSkipsTheOtherUnitsOfAMemberFile(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b"})

	got, err := runPaths(t, root, testConfig(langAlpha), []string{"order.alpha"}, splitOrder())

	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount(), "Other has no code in scope")
	require.Len(t, got.Uncovered, 1)
	assert.Equal(t, 2, got.Uncovered[0].Count, "the decorators of Order in both files, not the one of Other")
}

func TestRunFullUncoveredCountsEveryUnit(t *testing.T) {
	root := writeTree(t, map[string]string{"order.alpha": "a", "order_more.alpha": "b"})

	got, err := run(t, root, testConfig(langAlpha), splitOrder())

	require.NoError(t, err)
	require.Len(t, got.Uncovered, 1)
	assert.Equal(t, 3, got.Uncovered[0].Count)
}
