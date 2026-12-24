// Package prompt renders the interactive cdd init interview with huh. It
// holds no rules of its own: defaults come in through initcmd.Answers, every
// answer goes back out unchanged, and initcmd.Build judges them.
package prompt

import (
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// ErrAborted is returned when the user cancels the interview with ctrl-c.
var ErrAborted = huh.ErrUserAborted

// Run walks through the interview and returns the answers. defaults pre-fills
// every question; det adds the file counts and, for a cut-short scan, the
// notice to the language question; specs are the languages on offer, in the
// order they are listed. Pages that do not apply to the answers given so far
// — the enforcement mode of a greenfield project, the items of an unselected
// language — stay hidden. Under a full terminal all pages run in one form
// where shift+tab navigates back; under TERM=dumb each visible page runs in
// accessible mode with color escapes stripped.
func Run(defaults initcmd.Answers, det detect.Detected, specs []config.LanguageSpec) (initcmd.Answers, error) {
	iv := newInterview(defaults, specs)
	var err error
	if isDumbTerminal() {
		err = iv.runAccessible(det, specs, os.Stdin, dumbOutput())
	} else {
		err = iv.form(det, specs).Run()
	}
	if err != nil {
		return iv.answers, err
	}
	return iv.result()
}

// ConfirmOverwrite asks whether the existing file at path may be replaced.
// The default answer is no.
func ConfirmOverwrite(path string) (bool, error) {
	overwrite := false
	form := confirmOverwriteForm(path, &overwrite)
	if isDumbTerminal() {
		form = form.WithOutput(dumbOutput())
	}
	err := form.Run()
	return overwrite, err
}

func confirmOverwriteForm(path string, overwrite *bool) *huh.Form {
	return huh.NewForm(huh.NewGroup(huh.NewConfirm().
		Title(fmt.Sprintf("%s already exists. Overwrite?", path)).
		Value(overwrite))).WithKeyMap(keyMap())
}

// isDumbTerminal reports whether TERM requests a dumb terminal, matching the
// condition under which huh runs forms in accessible mode.
func isDumbTerminal() bool {
	return os.Getenv("TERM") == "dumb"
}

// dumbOutput wraps stdout with colorprofile so ANSI styling emitted by huh's
// accessible prompts is stripped on dumb terminals.
func dumbOutput() io.Writer {
	return colorprofile.NewWriter(os.Stdout, os.Environ())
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
