package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// measureOne runs cfg over one file at path whose single unit has the
// given occurrences, and returns that unit.
func measureOne(t *testing.T, cfg *config.Config, path string, occurrences ...Occurrence) UnitReport {
	t.Helper()
	root := writeTree(t, map[string]string{path: "x"})
	unit := Unit{Name: "U", Kind: kindClass, Line: 1, Col: 1, Occurrences: occurrences}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: FileResult{Units: []Unit{unit}}}
	got, err := run(t, root, cfg, alpha)
	require.NoError(t, err)
	require.Equal(t, 1, got.UnitCount())
	return got.Files[0].Units[0]
}

func occurrence(item config.ItemID, line int) Occurrence {
	return Occurrence{Item: item, Line: line, Col: 1, Count: 1}
}

func keyed(item config.ItemID, line int, key string) Occurrence {
	o := occurrence(item, line)
	o.Key = key
	return o
}

func withItems(items map[config.ItemID]config.ItemSetting) *config.Config {
	cfg := testConfig(langAlpha)
	cfg.Items[langAlpha] = config.PatternItems{{Pattern: config.PatternAll, Items: items}}
	return cfg
}

func TestScoreCountsEachKeyOfACouplingItemOnce(t *testing.T) {
	cfg := withItems(map[config.ItemID]config.ItemSetting{config.ItemContextualCoupling: points(1)})

	unit := measureOne(t, cfg, "a.alpha",
		keyed(config.ItemContextualCoupling, 5, "p.Money"),
		keyed(config.ItemContextualCoupling, 2, "p.Money"),
		keyed(config.ItemContextualCoupling, 7, "p.Plan"),
	)

	assert.Equal(t, 2, unit.Total, "two distinct types")
	require.Len(t, unit.Occurrences, 2)
	assert.Equal(t, 2, unit.Occurrences[0].Line, "the first reference to Money is kept")
	assert.Equal(t, 7, unit.Occurrences[1].Line)
}

func TestScoreListsAnOccurrenceOutsideTheUnitFilesLast(t *testing.T) {
	elsewhere := occurrence(config.ItemConditionalBranch, 1)
	elsewhere.Path = "elsewhere.alpha"

	unit := measureOne(t, testConfig(langAlpha), "a.alpha", elsewhere, occurrence(config.ItemConditionalBranch, 9))

	require.Len(t, unit.Occurrences, 2)
	assert.Equal(t, "a.alpha", unit.Occurrences[0].Path)
	assert.Equal(t, "elsewhere.alpha", unit.Occurrences[1].Path, "a file the unit does not span comes last")
}

func TestScoreAppliesAnItemOnlyToItsSide(t *testing.T) {
	cfg := withItems(map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: points(1),
		config.ItemFunctionArgument:  {Points: 1, AppliesTo: config.SideProduction},
	})
	cfg.Tests = []string{"**/*_test.alpha"}
	occurrences := []Occurrence{occurrence(config.ItemConditionalBranch, 2), occurrence(config.ItemFunctionArgument, 3)}

	production := measureOne(t, cfg, "a.alpha", occurrences...)
	test := measureOne(t, cfg, "a_test.alpha", occurrences...)

	assert.Equal(t, config.SideProduction, production.Side)
	assert.Equal(t, 2, production.Total)
	assert.Equal(t, config.SideTest, test.Side)
	assert.Equal(t, 1, test.Total, "function_argument applies to production only")
	assert.Equal(t, []ItemScore{{Item: config.ItemConditionalBranch, Count: 1, Points: 1, Subtotal: 1}}, test.Items)
}

func TestScoreDropsASupersededOccurrenceWhenTheOtherItemIsConfigured(t *testing.T) {
	superseded := occurrence(config.ItemConditionalBranch, 2)
	superseded.SupersededBy = config.ItemErrorCheck
	errorCheck := occurrence(config.ItemErrorCheck, 2)
	both := withItems(map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: points(1), config.ItemErrorCheck: points(1),
	})
	branchOnly := withItems(map[config.ItemID]config.ItemSetting{config.ItemConditionalBranch: points(1)})

	withCheck := measureOne(t, both, "a.alpha", superseded, errorCheck)
	withoutCheck := measureOne(t, branchOnly, "a.alpha", superseded, errorCheck)

	assert.Equal(t, []ItemScore{
		{Item: config.ItemConditionalBranch, Count: 0, Points: 1, Subtotal: 0},
		{Item: config.ItemErrorCheck, Count: 1, Points: 1, Subtotal: 1},
	}, withCheck.Items)
	assert.Equal(t, []ItemScore{{Item: config.ItemConditionalBranch, Count: 1, Points: 1, Subtotal: 1}},
		withoutCheck.Items, "without error_check the if is a branch")
}

func TestScoreDropsASupersededOccurrenceWhenTheOtherItemSkipsTheSide(t *testing.T) {
	superseded := occurrence(config.ItemConditionalBranch, 2)
	superseded.SupersededBy = config.ItemErrorCheck
	cfg := withItems(map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: points(1),
		config.ItemErrorCheck:        {Points: 1, AppliesTo: config.SideProduction},
	})
	cfg.Tests = []string{"**/*_test.alpha"}

	unit := measureOne(t, cfg, "a_test.alpha", superseded)

	assert.Equal(t, 0, unit.Total, "the error check counts nothing in a test file, and is no branch there")
}

func TestScoreStatusComparesTheTotalWithTheLimit(t *testing.T) {
	tests := map[string]struct {
		branches int
		status   Status
	}{
		"below":        {branches: 9, status: StatusOK},
		"at the limit": {branches: 10, status: StatusAtLimit},
		"above":        {branches: 11, status: StatusViolation},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			o := occurrence(config.ItemConditionalBranch, 2)
			o.Count = tt.branches

			unit := measureOne(t, testConfig(langAlpha), "a.alpha", o)

			assert.Equal(t, tt.status, unit.Status)
		})
	}
}

func TestRunAtLimitNeverBlocks(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha",
		result: oneUnit("A", map[config.ItemID]int{config.ItemConditionalBranch: 10})}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.NoError(t, err)
	assert.Equal(t, 1, got.AtLimit())
	assert.Zero(t, got.Violations())
	assert.False(t, got.Blocked)
}

func TestScoreUsesTheTestLimitForATestUnit(t *testing.T) {
	cfg := testConfig(langAlpha)
	cfg.Tests = []string{"**/*_test.alpha"}
	cfg.TestICPLimits = map[config.Language]config.PatternLimits{
		langAlpha: {{Pattern: config.PatternAll, Limit: 14}},
	}

	test := measureOne(t, cfg, "a_test.alpha")
	production := measureOne(t, cfg, "a.alpha")

	assert.Equal(t, 14, test.Limit)
	assert.Equal(t, 10, production.Limit)
}

func TestScoreFallsBackToTheProductionLimitWithoutATestLimit(t *testing.T) {
	cfg := testConfig(langAlpha)
	cfg.Tests = []string{"**/*_test.alpha"}

	unit := measureOne(t, cfg, "a_test.alpha")

	assert.Equal(t, config.SideTest, unit.Side)
	assert.Equal(t, 10, unit.Limit)
}

func TestRunExcludeWinsOverTests(t *testing.T) {
	root := writeTree(t, map[string]string{"a_test.alpha": "a", "b.alpha": "b"})
	cfg := testConfig(langAlpha)
	cfg.Tests = []string{"**/*_test.alpha"}
	cfg.Exclude = []string{"**/*_test.alpha"}
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	assert.Equal(t, []string{"b.alpha"}, paths(got.Files))
	assert.Equal(t, []string{"b.alpha"}, alpha.fullPaths(), "an excluded test file is read for its declarations only")
}
