package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

func TestNewInterviewStartsOnTheDefaultChoices(t *testing.T) {
	iv := newInterview(initcmd.Answers{}, testSpecs())
	assert.Equal(t, config.ProjectGreenfield, iv.answers.ProjectType)
	assert.Equal(t, config.ModeStrictOnNewOnly, iv.answers.LegacyMode)
	assert.Empty(t, iv.limitRaw, "the default limit leaves the input empty")
}

func TestNewInterviewKeepsTheGivenChoices(t *testing.T) {
	given := initcmd.Answers{ProjectType: config.ProjectLegacy, LegacyMode: config.ModeMeasureOnly, Limit: 30}
	iv := newInterview(given, testSpecs())
	assert.Equal(t, config.ProjectLegacy, iv.answers.ProjectType)
	assert.Equal(t, config.ModeMeasureOnly, iv.answers.LegacyMode)
	assert.Equal(t, "30", iv.limitRaw)
}

func TestNewInterviewSeedsEveryLanguage(t *testing.T) {
	iv := newInterview(initcmd.Answers{Items: []config.ItemID{config.ItemLoop}, Packages: []string{"acme", "corp"}},
		testSpecs())
	assert.Len(t, iv.selections, len(testSpecs()))
	assert.Equal(t, []config.ItemID{config.ItemLoop}, *iv.selections[langAlpha])
	assert.Equal(t, "acme, corp", *iv.pkgRaws[langDelta])
}

func TestInterviewPagesAskEveryQuestion(t *testing.T) {
	iv := newInterview(initcmd.Answers{}, testSpecs())
	pages := iv.pages(detect.Detected{}, testSpecs())
	assert.Len(t, pages, 5+2*len(testSpecs()), "five project pages plus items and packages per language")
}

func TestInterviewResultReadsTheRawInputs(t *testing.T) {
	iv := newInterview(initcmd.Answers{Packages: []string{"stale"}}, testSpecs())
	iv.answers.Languages = []config.Language{langAlpha, langBeta}
	iv.limitRaw = " 12 "
	*iv.selections[langAlpha] = []config.ItemID{config.ItemLoop}
	*iv.pkgRaws[langAlpha] = " a , b ,"
	*iv.pkgRaws[langBeta] = " , "
	*iv.pkgRaws[langGamma] = "unselected"

	a, err := iv.result()
	require.NoError(t, err)
	assert.Equal(t, 12, a.Limit)
	assert.Equal(t, []config.ItemID{config.ItemLoop}, a.ItemsByLanguage[langAlpha])
	assert.Equal(t, map[config.Language][]string{langAlpha: {"a", "b"}}, a.PackagesByLanguage,
		"an empty list and an unselected language are left out")
	assert.Nil(t, a.Packages, "every language carries its own list")
}

func TestInterviewResultLimitInput(t *testing.T) {
	iv := newInterview(initcmd.Answers{Limit: 9}, testSpecs())
	iv.limitRaw = "  "
	a, err := iv.result()
	require.NoError(t, err)
	assert.Zero(t, a.Limit, "an emptied input keeps the default")

	iv.limitRaw = "ten"
	a, err = iv.result()
	assert.Error(t, err)
	assert.Zero(t, a.Limit)
}
