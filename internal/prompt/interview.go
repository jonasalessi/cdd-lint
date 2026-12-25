package prompt

import (
	"io"
	"strings"

	"charm.land/huh/v2"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// page pairs a form group with its optional hide predicate so both TUI mode
// (which attaches WithHideFunc to one form) and accessible mode (which skips
// hidden groups between per-page forms) apply the same visibility rules.
type page struct {
	group  *huh.Group
	hidden func() bool
}

func (p page) isHidden() bool {
	return p.hidden != nil && p.hidden()
}

// interview is the state the form pages write into while the user answers:
// the answers themselves and the raw inputs read back into them once the
// form is done.
type interview struct {
	answers    initcmd.Answers
	askedMode  string
	limitRaw   string
	selections map[config.Language]*[]config.ItemID
	pkgRaws    map[config.Language]*string
}

// newInterview pre-fills the state from defaults: the choices the form
// starts on, the limit input and, for every language in specs, its seeded
// item selection and package list.
func newInterview(defaults initcmd.Answers, specs []config.LanguageSpec) *interview {
	a := withFormDefaults(defaults)
	iv := &interview{
		answers:    a,
		askedMode:  defaults.LegacyMode,
		limitRaw:   limitText(a.Limit),
		selections: make(map[config.Language]*[]config.ItemID, len(specs)),
		pkgRaws:    make(map[config.Language]*string, len(specs)),
	}
	for _, spec := range specs {
		sel := initcmd.SeedItems(a, spec)
		raw := strings.Join(initcmd.SeedPackages(a, spec.ID), ", ")
		iv.selections[spec.ID] = &sel
		iv.pkgRaws[spec.ID] = &raw
	}
	return iv
}

// withFormDefaults fills the choices the form must start on: a greenfield
// project, and strict_on_new_only should the user switch to legacy.
func withFormDefaults(a initcmd.Answers) initcmd.Answers {
	if a.ProjectType == "" {
		a.ProjectType = config.ProjectGreenfield
	}
	if a.LegacyMode == "" {
		a.LegacyMode = config.ModeStrictOnNewOnly
	}
	return a
}

// pages lists the form pages in the order they are asked: the questions of
// the whole project, the items of every language, the packages of every
// language, then the excludes. The enforcement mode shows only for a legacy
// project and a per-language page only while its language is selected.
func (iv *interview) pages(det detect.Detected, specs []config.LanguageSpec) []page {
	a := &iv.answers
	langs := newLockedValue(&a.Languages)
	projectType := newLockedValue(&a.ProjectType)
	limitRaw := newLockedValue(&iv.limitRaw)
	pages := []page{
		{group: languagesGroup(langs, det, specs)},
		{group: projectTypeGroup(projectType)},
		{group: legacyModeGroup(a), hidden: func() bool { return hideLegacyMode(projectType.Get()) }},
		{group: limitGroup(projectType, limitRaw)},
	}
	for _, spec := range specs {
		pages = append(pages, languagePage(spec.ID, langs, itemsGroup(spec, iv.selections[spec.ID])))
	}
	for _, spec := range specs {
		pages = append(pages, languagePage(spec.ID, langs, packagesGroup(spec, iv.pkgRaws[spec.ID])))
	}
	return append(pages, page{group: excludesGroup(a, langs, specs)})
}

// form joins the pages into one interactive TUI form with the arrow keys of
// keyMap. Accessible mode is disabled explicitly so TUI-mode callers and tests
// stay in TUI mode even when TERM=dumb is set in the environment.
func (iv *interview) form(det detect.Detected, specs []config.LanguageSpec) *huh.Form {
	pages := iv.pages(det, specs)
	groups := make([]*huh.Group, len(pages))
	for i, p := range pages {
		g := p.group
		if p.hidden != nil {
			g = g.WithHideFunc(p.hidden)
		}
		groups[i] = g
	}
	return huh.NewForm(groups...).WithAccessible(false).WithKeyMap(keyMap())
}

// runAccessible runs each visible page as its own accessible form. huh's
// accessible runner ignores WithHideFunc, so evaluating each page's predicate
// after prior answers keeps inapplicable questions out of dumb-terminal runs.
func (iv *interview) runAccessible(
	det detect.Detected,
	specs []config.LanguageSpec,
	in io.Reader,
	out io.Writer,
) error {
	for _, p := range iv.pages(det, specs) {
		if p.isHidden() {
			continue
		}
		err := huh.NewForm(p.group).
			WithAccessible(true).
			WithInput(in).
			WithOutput(out).
			Run()
		if err != nil {
			return err
		}
	}
	return nil
}

// languagePage hides group while lang is not among the selected languages.
func languagePage(lang config.Language, langs *lockedValue[[]config.Language], group *huh.Group) page {
	return page{
		group:  group,
		hidden: func() bool { return hideLanguagePage(lang, langs.Get()) },
	}
}

// result reads the raw inputs back into the answers: the limit, and the
// items and packages of the selected languages only. When the enforcement-mode
// page is hidden, LegacyMode reverts to the value passed into the interview
// so the form's synthetic default never looks like a user-supplied flag. The
// flat package list is dropped, since every language now carries its own.
func (iv *interview) result() (initcmd.Answers, error) {
	a := iv.answers
	if hideLegacyMode(a.ProjectType) {
		a.LegacyMode = iv.askedMode
	}
	var err error
	if a.Limit, err = parsedLimit(iv.limitRaw); err != nil {
		return a, err
	}
	a.ItemsByLanguage = make(map[config.Language][]config.ItemID, len(a.Languages))
	a.PackagesByLanguage = make(map[config.Language][]string, len(a.Languages))
	for _, lang := range a.Languages {
		a.ItemsByLanguage[lang] = *iv.selections[lang]
		if pkgs := parseCSV(*iv.pkgRaws[lang]); len(pkgs) > 0 {
			a.PackagesByLanguage[lang] = pkgs
		}
	}
	a.Packages = nil
	return a, nil
}
