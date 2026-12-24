// Package prompt renders the interactive cdd init interview with huh. It
// holds no rules of its own: defaults come in through initcmd.Answers, every
// answer goes back out unchanged, and initcmd.Build judges them.
package prompt

import (
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/term"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// ErrAborted is returned when the user cancels the interview with ctrl-c.
var ErrAborted = huh.ErrUserAborted

type stdio struct {
	in  io.Reader
	out io.Writer
	err io.Writer
}

// Run walks through the interview and returns the answers. defaults pre-fills
// every question; det adds the file counts and, for a cut-short scan, the
// notice to the language question; specs are the languages on offer, in the
// order they are listed. Pages that do not apply to the answers given so far
// — the enforcement mode of a greenfield project, the items of an unselected
// language — stay hidden. Under a full terminal all pages run in one form
// where shift+tab navigates back; under TERM=dumb each visible page runs in
// accessible mode with color escapes stripped.
func Run(defaults initcmd.Answers, det detect.Detected, specs []config.LanguageSpec) (initcmd.Answers, error) {
	return runWith(defaults, det, specs, stdio{in: os.Stdin, out: os.Stdout, err: os.Stderr})
}

func runWith(
	defaults initcmd.Answers,
	det detect.Detected,
	specs []config.LanguageSpec,
	io stdio,
) (initcmd.Answers, error) {
	iv := newInterview(defaults, specs)
	var err error
	if isDumbTerminal() {
		err = iv.runAccessible(det, specs, io.in, dumbOutput(io.out))
	} else {
		err = iv.form(det, specs).
			WithTheme(terminalTheme(io.in, io.err)).
			WithInput(io.in).
			WithOutput(io.err).
			Run()
	}
	if err != nil {
		return iv.answers, err
	}
	return iv.result()
}

// ConfirmOverwrite asks whether the existing file at path may be replaced.
// The default answer is no.
func ConfirmOverwrite(path string) (bool, error) {
	return confirmOverwriteWith(path, stdio{in: os.Stdin, out: os.Stdout, err: os.Stderr})
}

func confirmOverwriteWith(path string, io stdio) (bool, error) {
	overwrite := false
	form := confirmOverwriteForm(path, &overwrite).WithInput(io.in)
	if isDumbTerminal() {
		form = form.WithOutput(dumbOutput(io.out))
	} else {
		form = form.WithTheme(terminalTheme(io.in, io.err)).WithOutput(io.err)
	}
	err := form.Run()
	return overwrite, err
}

func confirmOverwriteForm(path string, overwrite *bool) *huh.Form {
	return huh.NewForm(huh.NewGroup(huh.NewConfirm().
		Title(fmt.Sprintf("%s already exists. Overwrite?", path)).
		Value(overwrite))).WithKeyMap(keyMap())
}

// terminalTheme builds the form theme for the terminal's current background.
// huh renders to stderr, so stderr is paired with stdin for the OSC 11 query.
// Non-terminal streams skip the query so Windows does not open CONIN$.
func terminalTheme(in io.Reader, out io.Writer) huh.Theme {
	return terminalThemeWith(in, out, isTTY, hasDarkBackground)
}

func terminalThemeWith(
	in io.Reader,
	out io.Writer,
	tty func(*os.File) bool,
	query func(*os.File, *os.File) bool,
) huh.Theme {
	inFile, inOK := in.(*os.File)
	outFile, outOK := out.(*os.File)
	if !inOK || !outOK || !tty(inFile) || !tty(outFile) {
		return theme(true)
	}
	return theme(query(inFile, outFile))
}

func isTTY(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

func hasDarkBackground(in, out *os.File) bool {
	return lipgloss.HasDarkBackground(in, out)
}

// theme wraps huh's Charm theme with a fixed dark/light decision and corrects
// its inverted Option and UnselectedOption foregrounds (huh v2.0.3 uses light
// gray 252 on light terminals and dark gray 235 on dark terminals).
func theme(dark bool) huh.Theme {
	return huh.ThemeFunc(func(bool) *huh.Styles {
		styles := huh.ThemeCharm(dark)
		normalFg := lipgloss.LightDark(dark)(lipgloss.Color("235"), lipgloss.Color("252"))
		styles.Focused.Option = styles.Focused.Option.Foreground(normalFg)
		styles.Focused.UnselectedOption = styles.Focused.UnselectedOption.Foreground(normalFg)
		styles.Blurred.Option = styles.Blurred.Option.Foreground(normalFg)
		styles.Blurred.UnselectedOption = styles.Blurred.UnselectedOption.Foreground(normalFg)
		return styles
	})
}

// isDumbTerminal reports whether TERM requests a dumb terminal, matching the
// condition under which huh runs forms in accessible mode.
func isDumbTerminal() bool {
	return os.Getenv("TERM") == "dumb"
}

// dumbOutput wraps stdout with colorprofile so ANSI styling emitted by huh's
// accessible prompts is stripped on dumb terminals.
func dumbOutput(w io.Writer) io.Writer {
	return colorprofile.NewWriter(w, os.Environ())
}

// keyMap extends huh's defaults so the arrow keys work the same way on every
// page. Select and multi-select already move their cursor with up and down;
// this adds them to the yes/no toggle and to moving between inputs, which
// otherwise answer only to left/right and tab.
func keyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Confirm.Toggle.SetKeys(append(km.Confirm.Toggle.Keys(), "up", "down")...)
	km.Input.Prev.SetKeys(append(km.Input.Prev.Keys(), "up")...)
	km.Input.Next.SetKeys(append(km.Input.Next.Keys(), "down")...)
	return km
}
