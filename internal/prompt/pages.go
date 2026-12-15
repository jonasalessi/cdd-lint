package prompt

import (
	"fmt"
	"slices"

	"github.com/charmbracelet/huh"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// sectionTitle frames a page title in rules so it stands out from the
// options below it.
func sectionTitle(title string) string {
	const rule = "================="
	return rule + " " + title + " " + rule
}

// languagesGroup asks which languages to configure, pre-checking the
// detected ones.
func languagesGroup(a *initcmd.Answers, det detect.Detected, specs []config.LanguageSpec) *huh.Group {
	description := "Detected languages are pre-checked"
	if det.Truncated {
		description += "; " + truncatedNotice(det.Elapsed)
	}
	return huh.NewGroup(huh.NewMultiSelect[config.Language]().
		Title(sectionTitle("Languages")).
		Description(description).
		Options(languageOptions(det, a.Languages, specs)...).
		Validate(validateLanguages).
		Value(&a.Languages))
}

// projectTypeGroup asks whether the project is greenfield or legacy.
func projectTypeGroup(a *initcmd.Answers) *huh.Group {
	greenfieldLabel := config.ProjectGreenfield + ": strict from day one, limit 7-14 (cdd.md 4A)"
	legacyLabel := config.ProjectLegacy + ": measure existing, enforce new, limit 20-40"
	return huh.NewGroup(huh.NewSelect[string]().
		Title(sectionTitle("Project type")).
		Options(
			huh.NewOption(greenfieldLabel, config.ProjectGreenfield),
			huh.NewOption(legacyLabel, config.ProjectLegacy),
		).
		Value(&a.ProjectType))
}

// legacyModeGroup asks for the enforcement mode of a legacy project.
func legacyModeGroup(a *initcmd.Answers) *huh.Group {
	return huh.NewGroup(huh.NewSelect[string]().
		Title(sectionTitle("Enforcement mode")).
		Options(
			huh.NewOption(config.ModeStrictOnNewOnly+": existing files are measured only, new files must comply",
				config.ModeStrictOnNewOnly),
			huh.NewOption(config.ModeBoyScout+": modified files must not raise their baseline ICP (baseline not yet supported)",
				config.ModeBoyScout),
			huh.NewOption(config.ModeMeasureOnly+": report only, never blocks CI", config.ModeMeasureOnly),
		).
		Value(&a.LegacyMode))
}

// limitGroup asks for the ICP limit as raw text, read back after the form.
func limitGroup(a *initcmd.Answers, raw *string) *huh.Group {
	// The char limit keeps huh's width math non-negative on very narrow
	// terminals, where rendering an empty input's placeholder panics.
	return huh.NewGroup(huh.NewInput().
		Title(sectionTitle("ICP limit")).
		CharLimit(4).
		PlaceholderFunc(func() string { return limitPlaceholder(a.ProjectType) }, &a.ProjectType).
		DescriptionFunc(func() string { return limitDescription(a.ProjectType, *raw) },
			&struct {
				ProjectType *string
				Raw         *string
			}{&a.ProjectType, raw}).
		Validate(validateLimit).
		Value(raw))
}

// itemsGroup asks which items the language of spec counts.
func itemsGroup(spec config.LanguageSpec, sel *[]config.ItemID) *huh.Group {
	name := languageLabel(spec, 0)
	return huh.NewGroup(huh.NewMultiSelect[config.ItemID]().
		Title(sectionTitle("Items — " + name)).
		Description(fmt.Sprintf("The %s template is pre-checked; each item costs its default points "+
			"(edit them in the file); pick at least one", name)).
		Options(itemOptionsFor(spec, *sel)...).
		Validate(validateItems).
		Value(sel))
}

// packagesGroup asks for the internal package prefixes of the language of
// spec as raw comma-separated text.
func packagesGroup(spec config.LanguageSpec, raw *string) *huh.Group {
	return huh.NewGroup(huh.NewInput().
		Title(sectionTitle("Internal packages — " + languageLabel(spec, 0))).
		Description(packagesHintFor(spec)).
		Value(raw))
}

// excludesGroup asks whether to exclude generated code and build output.
func excludesGroup(a *initcmd.Answers, specs []config.LanguageSpec) *huh.Group {
	return huh.NewGroup(huh.NewConfirm().
		Title(sectionTitle("Exclude generated code and build output?")).
		DescriptionFunc(func() string { return excludesDescription(a.Languages, specs) }, &a.Languages).
		Value(&a.DefaultExcludes))
}

// hideLegacyMode hides the enforcement-mode page for greenfield projects.
func hideLegacyMode(projectType string) bool {
	return projectType != config.ProjectLegacy
}

// hideLanguagePage hides a per-language page of an unselected language.
func hideLanguagePage(lang config.Language, selected []config.Language) bool {
	return !slices.Contains(selected, lang)
}
