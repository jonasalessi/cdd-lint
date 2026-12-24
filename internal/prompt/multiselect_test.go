package prompt

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

var ansiEscapeRE = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiEscapeRE.ReplaceAllString(s, "")
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func longItemsSpec() config.LanguageSpec {
	items := []config.ItemID{
		config.ItemConditionalBranch,
		config.ItemLoop,
		config.ItemSwitchCase,
		config.ItemContextualCoupling,
		config.ItemFunctionArgument,
		config.ItemStdlibCoupling,
		config.ItemLocalVariable,
	}
	desc := map[config.ItemID]string{
		config.ItemConditionalBranch: "each if, else if, else, and ternary branch inside a function body",
		config.ItemLoop:              "each for, while, do-while, and collection iteration helper method across the unit",
		config.ItemSwitchCase:        "each case branch and default clause inside a switch statement",
		config.ItemContextualCoupling: "each distinct project type referenced from another internal package declared in internal_coupling.packages " +
			"so the reader must track extra collaborators across package boundaries tail-contextual",
		config.ItemFunctionArgument: "each function literal, arrow callback, or method reference passed directly as a call argument " +
			"where nested control flow adds cognitive load for the reader tail-funcarg",
		config.ItemStdlibCoupling: "each distinct standard library package imported by the file tail-stdlib",
		config.ItemLocalVariable:  "each local variable declaration inside a function body tail-localvar",
	}
	return config.LanguageSpec{
		ID:           langAlpha,
		DisplayName:  "Alpha",
		Extensions:   []string{".alpha"},
		Items:        items,
		Descriptions: desc,
		Defaults: config.Defaults{
			Items: map[config.ItemID]config.ItemSetting{
				config.ItemConditionalBranch: {Points: 1},
			},
		},
		DetectPackages: noPackages,
	}
}

func advanceToItemsPage(t *testing.T, form *huh.Form) {
	t.Helper()
	for range 10 {
		m := sectionTitleRE.FindStringSubmatch(stripANSI(form.View()))
		if len(m) > 1 && strings.HasPrefix(m[1], "Items") {
			return
		}
		form.NextGroup()
	}
	t.Fatalf("did not reach Items page; last view:\n%s", stripANSI(form.View()))
}

func TestMultiSelectLanguagesShowsAllOptionsIncludingFourthDetected(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	det := detect.Detected{Counts: map[config.Language]int{langDelta: 1}}
	iv := newInterview(initcmd.Answers{Languages: []config.Language{langDelta}}, testSpecs())
	form := iv.form(det, testSpecs())
	form.Init()
	form.Update(tea.WindowSizeMsg{Width: 100, Height: 40})

	plain := stripANSI(form.View())
	assert.Contains(t, plain, "Alpha")
	assert.Contains(t, plain, "Beta")
	assert.Contains(t, plain, "Gamma")
	assert.Contains(t, plain, "> ✓ delta (1 file)")
}

func TestMultiSelectLanguagesShowsAllOptionsWithWrappedTruncatedNotice(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	det := detect.Detected{
		Truncated: true,
		Elapsed:   5 * time.Second,
		Counts:    map[config.Language]int{langDelta: 1},
	}
	iv := newInterview(initcmd.Answers{Languages: []config.Language{langDelta}}, testSpecs())
	form := iv.form(det, testSpecs())
	form.Init()
	form.Update(tea.WindowSizeMsg{Width: 45, Height: 40})

	plain := stripANSI(form.View())
	assert.Contains(t, plain, "Alpha")
	assert.Contains(t, plain, "Beta")
	assert.Contains(t, plain, "Gamma")
	assert.Contains(t, plain, "delta (1 file)")
}

func TestMultiSelectItemsWrapsCompleteDescriptionsAndShowsLastItems(t *testing.T) {
	spec := longItemsSpec()
	specs := []config.LanguageSpec{spec}

	for _, size := range []struct {
		name          string
		width, height int
	}{
		{name: "140x50", width: 140, height: 50},
		{name: "80x30", width: 80, height: 30},
	} {
		t.Run(size.name, func(t *testing.T) {
			t.Setenv("TERM", "xterm-256color")
			iv := newInterview(initcmd.Answers{
				Languages: []config.Language{spec.ID},
				Items:     spec.Items[:5],
			}, specs)
			form := iv.form(detect.Detected{}, specs)
			form.Init()
			form.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			advanceToItemsPage(t, form)

			view := form.View()
			plain := stripANSI(view)
			norm := normalizeSpaces(plain)

			assert.Contains(t, norm, "tail-contextual", "wrapped contextual_coupling description must not be truncated")
			assert.Contains(t, norm, "tail-funcarg", "wrapped function_argument description must not be truncated")
			assert.Contains(t, norm, "tail-stdlib", "penultimate item must be visible")
			assert.Contains(t, norm, "tail-localvar", "last item must be visible")
			for _, id := range spec.Items {
				assert.Contains(t, norm, string(id))
			}
			for line := range strings.SplitSeq(plain, "\n") {
				assert.LessOrEqual(t, lipgloss.Width(line), size.width, "line must fit within terminal width: %q", line)
			}
		})
	}
}

func TestMultiSelectShortTerminalClampsAndRestoresOnResize(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	spec := longItemsSpec()
	specs := []config.LanguageSpec{spec}

	iv := newInterview(initcmd.Answers{
		Languages: []config.Language{spec.ID},
		Items:     spec.Items[:5],
	}, specs)
	form := iv.form(detect.Detected{}, specs)
	form.Init()
	advanceToItemsPage(t, form)

	form.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	shortFieldHeight := lipgloss.Height(form.GetFocusedField().View())
	assert.LessOrEqual(t, shortFieldHeight, 12, "field height must be clamped for a short terminal")

	// Resize back up to a tall terminal and verify all items and descriptions are restored.
	form.Update(tea.WindowSizeMsg{Width: 140, Height: 50})
	norm := normalizeSpaces(stripANSI(form.View()))
	assert.Contains(t, norm, "tail-contextual")
	assert.Contains(t, norm, "tail-funcarg")
	assert.Contains(t, norm, "tail-stdlib")
	assert.Contains(t, norm, "tail-localvar")
}

func TestMultiSelectKeyNavigationPreservesResizeWrapper(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	spec := longItemsSpec()
	specs := []config.LanguageSpec{spec}

	iv := newInterview(initcmd.Answers{
		Languages: []config.Language{spec.ID},
		Items:     spec.Items[:5],
	}, specs)
	form := iv.form(detect.Detected{}, specs)
	form.Init()
	advanceToItemsPage(t, form)

	form.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	_, _ = form.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	// After key navigation, the field must still be wrapped so resizing back up restores all items.
	form.Update(tea.WindowSizeMsg{Width: 140, Height: 50})
	plain := stripANSI(form.View())
	norm := normalizeSpaces(plain)
	require.Contains(t, norm, "tail-contextual")
	assert.Contains(t, norm, "tail-funcarg")
	assert.Contains(t, norm, "tail-stdlib")
	assert.Contains(t, norm, "tail-localvar")
}

func TestMultiSelectWithCustomThemeWrapsOptions(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	spec := longItemsSpec()
	specs := []config.LanguageSpec{spec}

	iv := newInterview(initcmd.Answers{
		Languages: []config.Language{spec.ID},
		Items:     spec.Items[:5],
	}, specs)
	form := iv.form(detect.Detected{}, specs).WithTheme(huh.ThemeFunc(huh.ThemeBase))
	form.Init()
	form.Update(tea.BackgroundColorMsg{})
	form.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	advanceToItemsPage(t, form)

	norm := normalizeSpaces(stripANSI(form.View()))
	assert.Contains(t, norm, "tail-contextual")
	assert.Contains(t, norm, "tail-localvar")
}
