package prompt

import (
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/huh"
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

// pageTitles walks the form of iv page by page, accepting every answer as
// it stands, and returns the title of each page it shows. It takes at most
// one step per page, so a page that refuses to be left cannot hang it.
func pageTitles(iv *interview) []string {
	sectionTitle := regexp.MustCompile(`=+ (.+?) =+`)
	form := iv.form(detect.Detected{}, testSpecs())
	form.Init()
	var titles []string
	pageCount := 5 + 2*len(testSpecs())
	for i := 0; i < pageCount && form.State == huh.StateNormal; i++ {
		titles = append(titles, sectionTitle.FindStringSubmatch(form.View())[1])
		form.NextGroup()
	}
	return titles
}

func TestInterviewShowsOnlyThePagesThatApply(t *testing.T) {
	tests := map[string]struct {
		projectType string
		want        []string
	}{
		"a greenfield project skips the enforcement mode": {
			projectType: config.ProjectGreenfield,
			want: []string{"Languages", "Project type", "ICP limit", "Items — Alpha", "Internal packages — Alpha",
				"Exclude generated code and build output?"},
		},
		"a legacy project asks for it": {
			projectType: config.ProjectLegacy,
			want: []string{"Languages", "Project type", "Enforcement mode", "ICP limit", "Items — Alpha",
				"Internal packages — Alpha", "Exclude generated code and build output?"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			iv := newInterview(initcmd.Answers{
				Languages:   []config.Language{langAlpha},
				ProjectType: tt.projectType,
				Items:       []config.ItemID{config.ItemLoop},
			}, testSpecs())

			titles := pageTitles(iv)

			assert.Equal(t, tt.want, titles, "the pages of the unselected languages stay hidden")
		})
	}
}

// TestInterviewAcceptingEveryPageKeepsTheDefaults runs the form on scripted
// keys. Only enter is pressed, since a key typed ahead may reach the page
// before or after the one it was meant for.
func TestInterviewAcceptingEveryPageKeepsTheDefaults(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		Packages:        []string{"example.com/acme"},
		DefaultExcludes: true,
	}, testSpecs())
	enterOnEveryPage := strings.NewReader(strings.Repeat("\r", 20))

	err := iv.form(detect.Detected{}, testSpecs()).
		WithInput(enterOnEveryPage).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()

	require.NoError(t, err)
	a, err := iv.result()
	require.NoError(t, err)
	assert.Equal(t, []config.Language{langAlpha}, a.Languages)
	assert.Equal(t, config.ProjectGreenfield, a.ProjectType)
	assert.Zero(t, a.Limit, "the empty input keeps the default")
	assert.Equal(t, map[config.Language][]config.ItemID{langAlpha: {config.ItemLoop}}, a.ItemsByLanguage)
	assert.Equal(t, map[config.Language][]string{langAlpha: {"example.com/acme"}}, a.PackagesByLanguage)
	assert.True(t, a.DefaultExcludes)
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
