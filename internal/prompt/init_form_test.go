package prompt

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

func TestValidateLimit(t *testing.T) {
	assert.NoError(t, validateLimit("10"))
	assert.NoError(t, validateLimit(" 1 "))
	assert.Error(t, validateLimit("0"))
	assert.Error(t, validateLimit("-2"))
	assert.Error(t, validateLimit("ten"))
	assert.Error(t, validateLimit("1.5"))
	assert.NoError(t, validateLimit(""), "empty keeps the project-type default")
	assert.NoError(t, validateLimit("  "))
}

func TestParseCSV(t *testing.T) {
	assert.Equal(t, []string{"a", "b.c"}, parseCSV(" a , b.c ,, "))
	assert.Nil(t, parseCSV(""))
	assert.Nil(t, parseCSV(" , "))
}

func TestValidateLanguages(t *testing.T) {
	assert.Error(t, validateLanguages(nil))
	assert.NoError(t, validateLanguages([]config.Language{langAlpha}))
}

func TestValidateItems(t *testing.T) {
	assert.Error(t, validateItems(nil))
	assert.NoError(t, validateItems([]config.ItemID{config.ItemLoop}), "one item is enough")
}

func TestLimitDescription(t *testing.T) {
	inBand := limitDescription(config.ProjectGreenfield, "10")
	assert.Contains(t, inBand, "7-14")
	assert.NotContains(t, inBand, "Warning")

	outOfBand := limitDescription(config.ProjectGreenfield, "50")
	assert.Contains(t, outOfBand, "Warning: 50 is outside the band")

	junk := limitDescription(config.ProjectLegacy, "abc")
	assert.Contains(t, junk, "20-40")
	assert.NotContains(t, junk, "Warning")
}

func TestLanguageLabel(t *testing.T) {
	assert.Equal(t, "Alpha", languageLabel(alphaSpec(), 0))
	assert.Equal(t, "Beta (1 file)", languageLabel(betaSpec(), 1))
	assert.Equal(t, "Gamma (12 files)", languageLabel(gammaSpec(), 12))
	assert.Equal(t, "delta", languageLabel(deltaSpec(), 0), "a spec without a display name shows its id")
}

func TestTruncatedNotice(t *testing.T) {
	notice := truncatedNotice(4 * time.Second)
	assert.Contains(t, notice, "scan stopped after 4s")
}

func TestLanguageOptionsPreselection(t *testing.T) {
	det := detect.Detected{Counts: map[config.Language]int{langAlpha: 2}}
	options := languageOptions(det, []config.Language{langAlpha}, testSpecs())
	assert.Len(t, options, len(testSpecs()))
	assert.Equal(t, "Alpha (2 files)", options[0].Key)
	assert.Equal(t, langAlpha, options[0].Value)
	assert.Equal(t, langDelta, options[3].Value, "specs order")
}

// TestGroupBuildersConstruct exercises every page builder; the interview
// tests drive the form they make up.
func TestGroupBuildersConstruct(t *testing.T) {
	a := initcmd.Answers{Languages: []config.Language{langAlpha}}
	det := detect.Detected{Truncated: true, Elapsed: time.Second,
		Counts: map[config.Language]int{langAlpha: 2}}
	raw := ""
	sel := []config.ItemID{config.ItemLoop}
	langs := newLockedValue(&a.Languages)
	projectType := newLockedValue(&a.ProjectType)
	limitRaw := newLockedValue(&raw)
	assert.NotNil(t, languagesGroup(langs, det, testSpecs()))
	assert.NotNil(t, projectTypeGroup(projectType))
	assert.NotNil(t, legacyModeGroup(&a))
	assert.NotNil(t, limitGroup(projectType, limitRaw))
	assert.NotNil(t, itemsGroup(alphaSpec(), &sel))
	assert.NotNil(t, packagesGroup(alphaSpec(), &raw))
	assert.NotNil(t, excludesGroup(&a, langs, testSpecs()))
}

func TestItemOptionsListTheSupportedItems(t *testing.T) {
	options := itemOptionsFor(alphaSpec(), []config.ItemID{config.ItemLoop})
	assert.Len(t, options, 3)
	assert.Equal(t, "conditional_branch: if, else if, else", options[0].Key, "labels carry the rule")
	assert.Equal(t, config.ItemLoop, options[2].Value)
}

// TestKeyMapArrowKeys pins the arrow keys the interview adds on top of huh's
// defaults, which already move the cursor of a select and a multi-select.
func TestKeyMapArrowKeys(t *testing.T) {
	km := keyMap()
	assert.Contains(t, km.Confirm.Toggle.Keys(), "up")
	assert.Contains(t, km.Confirm.Toggle.Keys(), "down")
	assert.Contains(t, km.Confirm.Toggle.Keys(), "left", "the defaults are kept")
	assert.Contains(t, km.Input.Prev.Keys(), "up")
	assert.Contains(t, km.Input.Prev.Keys(), "shift+tab", "the defaults are kept")
	assert.Contains(t, km.Input.Next.Keys(), "down")
	assert.Contains(t, km.Select.Up.Keys(), "up")
	assert.Contains(t, km.MultiSelect.Down.Keys(), "down")
}

func TestHidePredicates(t *testing.T) {
	assert.True(t, hideLegacyMode(config.ProjectGreenfield))
	assert.False(t, hideLegacyMode(config.ProjectLegacy))

	selected := []config.Language{langAlpha}
	assert.False(t, hideLanguagePage(langAlpha, selected))
	assert.True(t, hideLanguagePage(langBeta, selected))
}

func TestLimitPlaceholder(t *testing.T) {
	assert.Equal(t, "7", limitPlaceholder(config.ProjectGreenfield))
	assert.Equal(t, "25", limitPlaceholder(config.ProjectLegacy))
}

func TestPackagesHintFor(t *testing.T) {
	assert.Contains(t, packagesHintFor(alphaSpec()), "example.com/acme/api")
	assert.Contains(t, packagesHintFor(betaSpec()), "com.acme.app")
	assert.NotContains(t, packagesHintFor(alphaSpec()), "com.acme.app")

	assert.NotContains(t, packagesHintFor(deltaSpec()), "e.g.",
		"a spec without an example gets none")
}

func TestExcludesDescription(t *testing.T) {
	desc := excludesDescription([]config.Language{langBeta, langGamma}, testSpecs())
	assert.Contains(t, desc, "**/target/**")
	assert.Equal(t, 1, strings.Count(desc, "**/build/**"), "shared globs listed once")
	assert.NotContains(t, desc, "vendor/**")

	assert.Empty(t, excludesDescription(nil, testSpecs()))
}

func TestIsDumbTerminal(t *testing.T) {
	tests := []struct {
		term string
		want bool
	}{
		{"dumb", true},
		{"xterm-256color", false},
		{"", false},
		{"DUMB", false},
	}
	for _, tt := range tests {
		t.Run("TERM="+tt.term, func(t *testing.T) {
			t.Setenv("TERM", tt.term)
			assert.Equal(t, tt.want, isDumbTerminal())
		})
	}
}

func TestConfirmOverwriteAccessibleHasNoANSI(t *testing.T) {
	tests := map[string]struct {
		input string
		want  bool
	}{
		"yes":     {input: "y\n", want: true},
		"no":      {input: "n\n", want: false},
		"default": {input: "\n", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			overwrite := false
			err := confirmOverwriteForm("cdd.config.yaml", &overwrite).
				WithAccessible(true).
				WithInput(strings.NewReader(tt.input)).
				WithOutput(colorprofile.NewWriter(&buf, []string{"TERM=dumb"})).
				Run()
			require.NoError(t, err)
			assert.Equal(t, tt.want, overwrite)
			assert.NotContains(t, buf.String(), "\x1b", "dumb terminal output must not contain ANSI escapes")
			assert.Contains(t, buf.String(), "cdd.config.yaml already exists. Overwrite?")
		})
	}
}

func TestThemeOptionForegrounds(t *testing.T) {
	tests := map[string]struct {
		dark   bool
		wantFg string
	}{
		"light": {dark: false, wantFg: "235"},
		"dark":  {dark: true, wantFg: "252"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			th := theme(tt.dark)
			wantFg := lipgloss.Color(tt.wantFg)
			wantTitleFg := huh.ThemeCharm(tt.dark).Focused.Title.GetForeground()

			for _, isDarkArg := range []bool{false, true} {
				styles := th.Theme(isDarkArg)
				assert.Equal(t, wantFg, styles.Focused.Option.GetForeground())
				assert.Equal(t, wantFg, styles.Focused.UnselectedOption.GetForeground())
				assert.Equal(t, wantFg, styles.Blurred.Option.GetForeground())
				assert.Equal(t, wantFg, styles.Blurred.UnselectedOption.GetForeground())
				assert.Equal(t, wantTitleFg, styles.Focused.Title.GetForeground())
			}
		})
	}

	lightTitleFg := theme(false).Theme(false).Focused.Title.GetForeground()
	darkTitleFg := theme(true).Theme(true).Focused.Title.GetForeground()
	assert.NotEqual(t, lightTitleFg, darkTitleFg, "ThemeCharm adaptive light/dark title colors must stay distinct")
}

func TestFormThemeRendersReadableUnselectedOptions(t *testing.T) {
	tests := map[string]struct {
		dark     bool
		wantSeq  string
		wrongSeq string
	}{
		"light": {dark: false, wantSeq: "\x1b[38;5;235m", wrongSeq: "\x1b[38;5;252m"},
		"dark":  {dark: true, wantSeq: "\x1b[38;5;252m", wrongSeq: "\x1b[38;5;235m"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TERM", "xterm-256color")
			iv := newInterview(initcmd.Answers{
				Languages: []config.Language{langAlpha},
				Items:     []config.ItemID{config.ItemLoop},
			}, testSpecs())
			form := iv.form(detect.Detected{}, testSpecs()).WithTheme(theme(tt.dark))
			form.Init()
			form.Update(tea.WindowSizeMsg{Width: 100, Height: 40})

			langView := form.View()
			assert.Contains(t, langView, tt.wantSeq+"Beta",
				"unselected MultiSelect option must use readable foreground")
			assert.NotContains(t, langView, tt.wrongSeq+"Beta")

			form.NextGroup()
			projView := form.View()
			unselected := config.ProjectLegacy + ":"
			assert.Contains(t, projView, tt.wantSeq+unselected,
				"unselected Select option must use readable foreground")
			assert.NotContains(t, projView, tt.wrongSeq+unselected)
		})
	}
}

func TestRunWithSelectsModeAndTheme(t *testing.T) {
	defaults := initcmd.Answers{
		Languages:       []config.Language{langAlpha},
		Items:           []config.ItemID{config.ItemLoop},
		DefaultExcludes: true,
	}

	t.Run("tui mode applies terminal theme", func(t *testing.T) {
		t.Setenv("TERM", "xterm-256color")
		var stdout, stderr bytes.Buffer
		in := strings.NewReader(strings.Repeat("\r", 20))
		a, err := runWith(defaults, detect.Detected{}, testSpecs(), stdio{in: in, out: &stdout, err: &stderr})
		require.NoError(t, err)
		assert.Equal(t, []config.Language{langAlpha}, a.Languages)
		assert.Empty(t, stdout.String())
		assert.NotEmpty(t, stderr.String())
	})

	t.Run("dumb mode runs accessible without ANSI", func(t *testing.T) {
		t.Setenv("TERM", "dumb")
		var stdout, stderr bytes.Buffer
		in := iotest.OneByteReader(strings.NewReader("0\n1\n\n0\n\ny\n"))
		a, err := runWith(defaults, detect.Detected{}, testSpecs(), stdio{in: in, out: &stdout, err: &stderr})
		require.NoError(t, err)
		assert.Equal(t, []config.Language{langAlpha}, a.Languages)
		assert.NotContains(t, stdout.String(), "\x1b")
		assert.Empty(t, stderr.String())
	})

	t.Run("abort returns error", func(t *testing.T) {
		t.Setenv("TERM", "xterm-256color")
		var stdout, stderr bytes.Buffer
		streams := stdio{in: strings.NewReader("\x03"), out: &stdout, err: &stderr}
		_, err := runWith(defaults, detect.Detected{}, testSpecs(), streams)
		assert.ErrorIs(t, err, ErrAborted)
	})
}

func TestConfirmOverwriteWithSelectsModeAndTheme(t *testing.T) {
	t.Run("tui mode", func(t *testing.T) {
		t.Setenv("TERM", "xterm-256color")
		var stdout, stderr bytes.Buffer
		streams := stdio{in: strings.NewReader("\r"), out: &stdout, err: &stderr}
		ok, err := confirmOverwriteWith("cdd.config.yaml", streams)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Empty(t, stdout.String())
		assert.NotEmpty(t, stderr.String())
	})

	t.Run("dumb mode", func(t *testing.T) {
		t.Setenv("TERM", "dumb")
		var stdout, stderr bytes.Buffer
		streams := stdio{in: strings.NewReader("y\n"), out: &stdout, err: &stderr}
		ok, err := confirmOverwriteWith("cdd.config.yaml", streams)
		require.NoError(t, err)
		assert.True(t, ok)
		assert.NotContains(t, stdout.String(), "\x1b")
		assert.Empty(t, stderr.String())
	})
}

func TestTerminalThemeWith(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = r.Close()
		_ = w.Close()
	})

	t.Run("non-tty files default to dark without querying", func(t *testing.T) {
		queried := false
		styles := terminalThemeWith(r, w, isTTY, func(_, _ *os.File) bool {
			queried = true
			return false
		}).Theme(false)
		assert.False(t, queried)
		assert.Equal(t, lipgloss.Color("252"), styles.Focused.Option.GetForeground())
	})

	t.Run("tty files use queried light background", func(t *testing.T) {
		alwaysTTY := func(*os.File) bool { return true }
		styles := terminalThemeWith(r, w, alwaysTTY, func(_, _ *os.File) bool {
			return false
		}).Theme(true)
		assert.Equal(t, lipgloss.Color("235"), styles.Focused.Option.GetForeground())
	})
}

func TestRunAndConfirmOverwriteUseProcessStdio(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")

	withProcessStdio := func(t *testing.T, input string) {
		t.Helper()
		inR, inW, err := os.Pipe()
		require.NoError(t, err)
		outR, outW, err := os.Pipe()
		require.NoError(t, err)
		errR, errW, err := os.Pipe()
		require.NoError(t, err)

		outDone := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, outR)
			close(outDone)
		}()
		errDone := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, errR)
			close(errDone)
		}()

		origIn, origOut, origErr := os.Stdin, os.Stdout, os.Stderr
		os.Stdin, os.Stdout, os.Stderr = inR, outW, errW
		t.Cleanup(func() {
			os.Stdin, os.Stdout, os.Stderr = origIn, origOut, origErr
			_ = inR.Close()
			_ = inW.Close()
			_ = outW.Close()
			_ = errW.Close()
			<-outDone
			<-errDone
			_ = outR.Close()
			_ = errR.Close()
		})

		_, err = inW.WriteString(input)
		require.NoError(t, err)
		require.NoError(t, inW.Close())
	}

	t.Run("Run", func(t *testing.T) {
		withProcessStdio(t, strings.Repeat("\r", 20))
		defaults := initcmd.Answers{
			Languages:       []config.Language{langAlpha},
			Items:           []config.ItemID{config.ItemLoop},
			DefaultExcludes: true,
		}
		a, err := Run(defaults, detect.Detected{}, testSpecs())
		require.NoError(t, err)
		assert.Equal(t, []config.Language{langAlpha}, a.Languages)
	})

	t.Run("ConfirmOverwrite", func(t *testing.T) {
		withProcessStdio(t, "\r")
		ok, err := ConfirmOverwrite("cdd.config.yaml")
		require.NoError(t, err)
		assert.False(t, ok)
	})
}
