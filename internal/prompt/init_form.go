// Package prompt renders the interactive cdd init interview with huh. It
// holds no rules of its own: defaults come in through initcmd.Answers, every
// answer goes back out unchanged, and initcmd.Build judges them.
package prompt

import (
	"fmt"

	"github.com/charmbracelet/huh"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// ErrAborted is returned when the user cancels the interview with ctrl-c.
var ErrAborted = huh.ErrUserAborted

// Run walks through the interview as one multi-page form and returns the
// answers. defaults pre-fills every question; det adds the file counts and,
// for a cut-short scan, the notice to the language question; specs are the
// languages on offer, in the order they are listed. Pages that do not apply
// to the answers given so far — the enforcement mode of a greenfield
// project, the items of an unselected language — stay hidden, and
// shift+tab navigates back.
func Run(defaults initcmd.Answers, det detect.Detected, specs []config.LanguageSpec) (initcmd.Answers, error) {
	iv := newInterview(defaults, specs)
	if err := huh.NewForm(iv.pages(det, specs)...).WithKeyMap(keyMap()).Run(); err != nil {
		return iv.answers, err
	}
	return iv.result()
}

// ConfirmOverwrite asks whether the existing file at path may be replaced.
// The default answer is no.
func ConfirmOverwrite(path string) (bool, error) {
	overwrite := false
	err := huh.NewForm(huh.NewGroup(huh.NewConfirm().
		Title(fmt.Sprintf("%s already exists. Overwrite?", path)).
		Value(&overwrite))).WithKeyMap(keyMap()).Run()
	return overwrite, err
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
