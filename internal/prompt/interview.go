package prompt

import (
	"strings"

	"charm.land/huh/v2"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// interview is the state the form pages write into while the user answers:
// the answers themselves and the raw inputs read back into them once the
// form is done.
type interview struct {
	answers    initcmd.Answers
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
func (iv *interview) pages(det detect.Detected, specs []config.LanguageSpec) []*huh.Group {
	a := &iv.answers
	langs := newLockedValue(&a.Languages)
	projectType := newLockedValue(&a.ProjectType)
	limitRaw := newLockedValue(&iv.limitRaw)
	groups := []*huh.Group{
		languagesGroup(langs, det, specs),
		projectTypeGroup(projectType),
		legacyModeGroup(a).WithHideFunc(func() bool { return hideLegacyMode(projectType.Get()) }),
		limitGroup(projectType, limitRaw),
	}
	for _, spec := range specs {
		groups = append(groups, languagePage(spec.ID, langs, itemsGroup(spec, iv.selections[spec.ID])))
	}
	for _, spec := range specs {
		groups = append(groups, languagePage(spec.ID, langs, packagesGroup(spec, iv.pkgRaws[spec.ID])))
	}
	return append(groups, excludesGroup(a, langs, specs))
}

// form joins the pages into the one form the interview runs, with the
// arrow keys of keyMap.
func (iv *interview) form(det detect.Detected, specs []config.LanguageSpec) *huh.Form {
	return huh.NewForm(iv.pages(det, specs)...).WithKeyMap(keyMap())
}

// languagePage hides page while lang is not among the selected languages.
func languagePage(lang config.Language, langs *lockedValue[[]config.Language], page *huh.Group) *huh.Group {
	return page.WithHideFunc(func() bool { return hideLanguagePage(lang, langs.Get()) })
}

// result reads the raw inputs back into the answers: the limit, and the
// items and packages of the selected languages only. The flat package list
// is dropped, since every language now carries its own.
func (iv *interview) result() (initcmd.Answers, error) {
	a := iv.answers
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
