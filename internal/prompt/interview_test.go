package prompt

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"charm.land/huh/v2"
	"github.com/charmbracelet/colorprofile"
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

var sectionTitleRE = regexp.MustCompile(`=+ (.+?) =+`)

// pageTitles walks the form of iv page by page, accepting every answer as
// it stands, and returns the title of each page it shows. It takes at most
// one step per page, so a page that refuses to be left cannot hang it.
func pageTitles(iv *interview) []string {
	form := iv.form(detect.Detected{}, testSpecs())
	form.Init()
	var titles []string
	pageCount := 5 + 2*len(testSpecs())
	for i := 0; i < pageCount && form.State == huh.StateNormal; i++ {
		titles = append(titles, sectionTitleRE.FindStringSubmatch(form.View())[1])
		form.NextGroup()
	}
	return titles
}

func extractSectionTitles(s string) []string {
	matches := sectionTitleRE.FindAllStringSubmatch(s, -1)
	titles := make([]string, len(matches))
	for i, m := range matches {
		titles[i] = m[1]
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
	assert.Empty(t, a.LegacyMode, "hidden enforcement mode stays unset for greenfield")
	assert.Zero(t, a.Limit, "the empty input keeps the default")
	assert.Equal(t, map[config.Language][]config.ItemID{langAlpha: {config.ItemLoop}}, a.ItemsByLanguage)
	assert.Equal(t, map[config.Language][]string{langAlpha: {"example.com/acme"}}, a.PackagesByLanguage)
	assert.True(t, a.DefaultExcludes)

	cfg, warnings, err := initcmd.Build(a, testSpecs())
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, config.ModeStrictAll, cfg.Enforcement.LegacyMode)
}

func TestInterviewAcceptingEveryPageKeepsPrefilledChoices(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha, langBeta},
		ProjectType:     config.ProjectLegacy,
		LegacyMode:      config.ModeMeasureOnly,
		Limit:           30,
		Items:           []config.ItemID{config.ItemConditionalBranch},
		DefaultExcludes: true,
	}, testSpecs())
	enterOnEveryPage := strings.NewReader(strings.Repeat("\r", 20))

	err := iv.form(detect.Detected{}, testSpecs()).
		WithInput(enterOnEveryPage).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()

	require.NoError(t, err)
	a, err := iv.result()
	require.NoError(t, err)
	assert.Equal(t, []config.Language{langAlpha, langBeta}, a.Languages)
	assert.Equal(t, config.ProjectLegacy, a.ProjectType)
	assert.Equal(t, config.ModeMeasureOnly, a.LegacyMode)
	assert.Equal(t, 30, a.Limit)
}

// TC-M4, TC-M5
func TestInterviewAcceptingEveryPageKeepsTheLegacyMode(t *testing.T) {
	tests := map[string]struct {
		given, want string
	}{
		"no mode given takes the default": {given: "", want: config.ModeStrictOnNewOnly},
		"strict_all given is kept":        {given: config.ModeStrictAll, want: config.ModeStrictAll},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			iv := newInterview(initcmd.Answers{
				Languages:   []config.Language{langAlpha},
				ProjectType: config.ProjectLegacy,
				LegacyMode:  tt.given,
				Items:       []config.ItemID{config.ItemLoop},
			}, testSpecs())
			enterOnEveryPage := strings.NewReader(strings.Repeat("\r", 20))

			err := iv.form(detect.Detected{}, testSpecs()).
				WithInput(enterOnEveryPage).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()

			require.NoError(t, err)
			a, err := iv.result()
			require.NoError(t, err)
			assert.Equal(t, tt.want, a.LegacyMode)
		})
	}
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

func TestInterviewResultLegacyMode(t *testing.T) {
	tests := map[string]struct {
		defaults       initcmd.Answers
		projectType    string
		formLegacyMode string
		wantMode       string
		wantWarnings   int
	}{
		"greenfield with empty default drops form selection": {
			defaults: initcmd.Answers{
				Languages: []config.Language{langAlpha},
				Items:     []config.ItemID{config.ItemLoop},
			},
			projectType:    config.ProjectGreenfield,
			formLegacyMode: config.ModeMeasureOnly,
			wantMode:       "",
			wantWarnings:   0,
		},
		"greenfield with explicit flag preserves it so build warns": {
			defaults: initcmd.Answers{
				Languages:  []config.Language{langAlpha},
				Items:      []config.ItemID{config.ItemLoop},
				LegacyMode: config.ModeBoyScout,
			},
			projectType:    config.ProjectGreenfield,
			formLegacyMode: config.ModeBoyScout,
			wantMode:       config.ModeBoyScout,
			wantWarnings:   1,
		},
		"legacy keeps the form default": {
			defaults: initcmd.Answers{
				Languages: []config.Language{langAlpha},
				Items:     []config.ItemID{config.ItemLoop},
			},
			projectType:    config.ProjectLegacy,
			formLegacyMode: config.ModeStrictOnNewOnly,
			wantMode:       config.ModeStrictOnNewOnly,
			wantWarnings:   0,
		},
		"legacy keeps the user selection": {
			defaults: initcmd.Answers{
				Languages: []config.Language{langAlpha},
				Items:     []config.ItemID{config.ItemLoop},
			},
			projectType:    config.ProjectLegacy,
			formLegacyMode: config.ModeMeasureOnly,
			wantMode:       config.ModeMeasureOnly,
			wantWarnings:   0,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			iv := newInterview(tt.defaults, testSpecs())
			iv.answers.ProjectType = tt.projectType
			iv.answers.LegacyMode = tt.formLegacyMode

			a, err := iv.result()
			require.NoError(t, err)
			assert.Equal(t, tt.wantMode, a.LegacyMode)

			_, warnings, err := initcmd.Build(a, testSpecs())
			require.NoError(t, err)
			assert.Len(t, warnings, tt.wantWarnings)
		})
	}
}

func TestInterviewEditingLimitHasNoRace(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		DefaultExcludes: true,
	}, testSpecs())
	// Languages -> Project type -> type and erase digits on ICP limit -> accept the rest.
	edits := strings.Repeat("12\x7f\x7f34\x7f\x7f", 10) + "15"
	keys := "\r\r" + edits + strings.Repeat("\r", 20)

	err := iv.form(detect.Detected{}, testSpecs()).
		WithInput(strings.NewReader(keys)).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()

	require.NoError(t, err)
	_, err = iv.result()
	require.NoError(t, err)
}

func TestInterviewSwitchingProjectTypeFromLimitHasNoRace(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		DefaultExcludes: true,
	}, testSpecs())
	// Enter the limit page, shift+tab back to project type, toggle down/up, repeat.
	const (
		shiftTab = "\x1b[Z"
		down     = "\x1b[B"
		up       = "\x1b[A"
	)
	keys := "\r" + strings.Repeat("\r"+shiftTab+down+up, 15) + strings.Repeat("\r", 20)

	err := iv.form(detect.Detected{}, testSpecs()).
		WithInput(strings.NewReader(keys)).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()

	require.NoError(t, err)
	a, err := iv.result()
	require.NoError(t, err)
	assert.Contains(t, []string{config.ProjectGreenfield, config.ProjectLegacy}, a.ProjectType)
}

func TestInterviewTogglingLanguagesWithExcludesHasNoRace(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha, langBeta},
		Items:           []config.ItemID{config.ItemConditionalBranch},
		DefaultExcludes: true,
	}, testSpecs())
	pages := iv.pages(detect.Detected{}, testSpecs())
	langPage := pages[0].group
	excludesPage := pages[len(pages)-1].group
	excludesPage.Init()
	// Confirm.Update returns a tea.Cmd that evaluates excludesGroup's
	// DescriptionFunc on a Bubble Tea worker goroutine; run it concurrently
	// with languagesGroup toggling a.Languages on the event-loop goroutine.
	_, descCmd := excludesPage.Update(nil)
	require.NotNil(t, descCmd)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 500 {
			descCmd()
		}
	}()

	keys := strings.Repeat(" ", 40) + "\r"
	err := huh.NewForm(langPage).WithAccessible(false).WithKeyMap(keyMap()).
		WithInput(strings.NewReader(keys)).WithOutput(io.Discard).WithTimeout(10 * time.Second).Run()
	<-done

	require.NoError(t, err)
	a, err := iv.result()
	require.NoError(t, err)
	assert.Contains(t, a.Languages, langBeta)
}

func runAccessibleDumb(t *testing.T, iv *interview, input string) (initcmd.Answers, string) {
	t.Helper()
	var buf bytes.Buffer
	out := colorprofile.NewWriter(&buf, []string{"TERM=dumb"})
	err := iv.runAccessible(detect.Detected{}, testSpecs(), iotest.OneByteReader(strings.NewReader(input)), out)
	require.NoError(t, err)
	a, err := iv.result()
	require.NoError(t, err)
	return a, buf.String()
}

func TestInterviewAccessibleGreenfieldSkipsInapplicablePages(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		Packages:        []string{"example.com/acme"},
		DefaultExcludes: true,
	}, testSpecs())

	a, out := runAccessibleDumb(t, iv, "0\n1\n\n0\n\ny\n")

	assert.NotContains(t, out, "\x1b", "dumb terminal output must not contain ANSI escapes")
	assert.Equal(t, []string{
		"Languages",
		"Project type",
		"ICP limit",
		"Items — Alpha",
		"Internal packages — Alpha",
		"Exclude generated code and build output?",
	}, extractSectionTitles(out))
	assert.Equal(t, []config.Language{langAlpha}, a.Languages)
	assert.Equal(t, config.ProjectGreenfield, a.ProjectType)
	assert.Empty(t, a.LegacyMode, "hidden enforcement mode stays unset for greenfield")
	assert.Zero(t, a.Limit)
	assert.Equal(t, map[config.Language][]config.ItemID{langAlpha: {config.ItemLoop}}, a.ItemsByLanguage)
	assert.Equal(t, map[config.Language][]string{langAlpha: {"example.com/acme"}}, a.PackagesByLanguage)
	assert.True(t, a.DefaultExcludes)
}

// TC-M3
func TestInterviewAccessibleLegacyAsksEnforcementMode(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		DefaultExcludes: true,
	}, testSpecs())

	a, out := runAccessibleDumb(t, iv, "0\n2\n4\n30\n0\n\nn\n")

	assert.NotContains(t, out, "\x1b", "dumb terminal output must not contain ANSI escapes")
	assert.Equal(t, []string{
		"Languages",
		"Project type",
		"Enforcement mode",
		"ICP limit",
		"Items — Alpha",
		"Internal packages — Alpha",
		"Exclude generated code and build output?",
	}, extractSectionTitles(out))
	assert.Equal(t, config.ProjectLegacy, a.ProjectType)
	assert.Equal(t, config.ModeMeasureOnly, a.LegacyMode)
	assert.Equal(t, 30, a.Limit)
	assert.False(t, a.DefaultExcludes)
}

// TC-M2
func TestInterviewAccessibleLegacyOffersStrictAll(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages: []config.Language{langAlpha},
		Items:     []config.ItemID{config.ItemLoop},
	}, testSpecs())

	a, out := runAccessibleDumb(t, iv, "0\n2\n1\n\n0\n\ny\n")

	assert.Contains(t, out, "strict_all: every unit must comply")
	assert.Equal(t, config.ModeStrictAll, a.LegacyMode)
}

func TestInterviewAccessibleChangingLanguagesUpdatesPages(t *testing.T) {
	iv := newInterview(initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemConditionalBranch},
		DefaultExcludes: true,
	}, testSpecs())

	// Toggle alpha off (1), beta on (2), confirm (0); greenfield (1); default limit;
	// keep beta items (0); set beta package; confirm default excludes (y).
	a, out := runAccessibleDumb(t, iv, "1\n2\n0\n1\n\n0\ncom.acme.beta\ny\n")

	assert.NotContains(t, out, "\x1b", "dumb terminal output must not contain ANSI escapes")
	assert.Equal(t, []string{
		"Languages",
		"Project type",
		"ICP limit",
		"Items — Beta",
		"Internal packages — Beta",
		"Exclude generated code and build output?",
	}, extractSectionTitles(out))
	assert.Equal(t, []config.Language{langBeta}, a.Languages)
	assert.Equal(t, map[config.Language][]config.ItemID{langBeta: {config.ItemConditionalBranch}}, a.ItemsByLanguage)
	assert.Equal(t, map[config.Language][]string{langBeta: {"com.acme.beta"}}, a.PackagesByLanguage)
}

type writeCounter struct {
	mu    sync.Mutex
	count int
}

func (w *writeCounter) Write(p []byte) (int, error) {
	w.mu.Lock()
	w.count++
	w.mu.Unlock()
	return len(p), nil
}

func (w *writeCounter) total() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.count
}

// TestInterviewDoesNotRedrawWhileIdle guards against a renderer loop when a
// form page is taller than the terminal (for example 72x24, or non-TTY height
// 0). With no input arriving, the form must draw the initial page and stay
// quiet instead of redrawing on every frame tick (bubbletea/v2 v2.0.2 emitted
// ~30+ writes over 600ms).
func TestInterviewDoesNotRedrawWhileIdle(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")

	iv := newInterview(initcmd.Answers{}, testSpecs())
	pr, pw := io.Pipe()
	t.Cleanup(func() {
		_ = pw.Close()
		_ = pr.Close()
	})

	out := &writeCounter{}
	err := iv.form(detect.Detected{}, testSpecs()).
		WithInput(pr).
		WithOutput(out).
		WithTimeout(600 * time.Millisecond).
		Run()

	require.ErrorIs(t, err, huh.ErrTimeout)
	writes := out.total()
	assert.Positive(t, writes, "the form must draw the initial page")
	assert.LessOrEqual(t, writes, 6, "an idle form taller than the terminal must not keep redrawing")
}
