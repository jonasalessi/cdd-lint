package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// errorCheckDoubt is an if counted as a branch that would be an error check.
func errorCheckDoubt() Doubt {
	return Doubt{
		Construct: config.ConstructErrorCheck, Question: "is x an error?", Path: "a.alpha", Line: 3,
		Counted: config.ItemConditionalBranch, Instead: config.ItemErrorCheck,
	}
}

// listedDoubts runs one alpha file holding d under items and returns the
// doubts the uncovered list keeps.
func listedDoubts(t *testing.T, items map[config.ItemID]config.ItemSetting, d Doubt) []Uncovered {
	t.Helper()
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", spec: coveringSpec(), result: FileResult{Doubts: []Doubt{d}}}
	got, err := run(t, root, withItems(items), alpha)
	require.NoError(t, err)
	return got.Uncovered
}

func TestRunListsADoubtWhoseAnswerChangesTheICP(t *testing.T) {
	items := map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: points(1),
		config.ItemErrorCheck:        points(0),
	}

	assert.Len(t, listedDoubts(t, items, errorCheckDoubt()), 1)
}

func TestRunDropsADoubtWhenBothAnswersGiveTheSamePoints(t *testing.T) {
	items := map[config.ItemID]config.ItemSetting{
		config.ItemConditionalBranch: points(1),
		config.ItemErrorCheck:        points(1),
	}

	assert.Empty(t, listedDoubts(t, items, errorCheckDoubt()))
}

func TestRunDropsADoubtWhoseOtherItemIsNotConfigured(t *testing.T) {
	items := map[config.ItemID]config.ItemSetting{config.ItemConditionalBranch: points(1)}

	assert.Empty(t, listedDoubts(t, items, errorCheckDoubt()))
}

func TestRunDropsADoubtWhoseOtherItemSkipsTheSideOfAnUncountedConstruct(t *testing.T) {
	d := Doubt{Construct: config.ConstructFunctionArgument, Question: "is f a function?", Path: "a.alpha", Line: 1,
		Instead: config.ItemFunctionArgument}
	items := map[config.ItemID]config.ItemSetting{
		config.ItemFunctionArgument: {Points: 1, AppliesTo: config.SideTest},
	}

	assert.Empty(t, listedDoubts(t, items, d), "a production file counts no function_argument either way")
}

func TestRunAlwaysListsADoubtThatNamesNoOtherItem(t *testing.T) {
	d := errorCheckDoubt()
	d.Counted, d.Instead = "", ""

	assert.Len(t, listedDoubts(t, map[config.ItemID]config.ItemSetting{config.ItemConditionalBranch: points(1)}, d), 1)
}
