package prompt

import (
	"fmt"
	"slices"

	"charm.land/huh/v2"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
)

// languageOptions lists every spec, labels the detected ones with their
// file count and pre-checks the defaults.
func languageOptions(
	det detect.Detected,
	selected []config.Language,
	specs []config.LanguageSpec,
) []huh.Option[config.Language] {
	out := make([]huh.Option[config.Language], 0, len(specs))
	for _, spec := range specs {
		out = append(out, huh.NewOption(languageLabel(spec, det.Counts[spec.ID]), spec.ID).
			Selected(slices.Contains(selected, spec.ID)))
	}
	return out
}

// languageLabel names the language for a page title or an option, with the
// file count when there is one. A spec without a display name shows its id.
func languageLabel(spec config.LanguageSpec, count int) string {
	label := spec.DisplayName
	if label == "" {
		label = string(spec.ID)
	}
	switch count {
	case 0:
		return label
	case 1:
		return label + " (1 file)"
	default:
		return fmt.Sprintf("%s (%d files)", label, count)
	}
}

// itemOptionsFor lists the items the language supports, each with its
// rule, and pre-checks the seed.
func itemOptionsFor(spec config.LanguageSpec, selected []config.ItemID) []huh.Option[config.ItemID] {
	out := make([]huh.Option[config.ItemID], 0, len(spec.Items))
	for _, id := range spec.Items {
		label := fmt.Sprintf("%s: %s", id, spec.Description(id))
		out = append(out, huh.NewOption(label, id).Selected(slices.Contains(selected, id)))
	}
	return out
}

// legacyModeRules says in one line what each enforcement mode does.
var legacyModeRules = map[string]string{
	config.ModeStrictAll:       "every unit must comply",
	config.ModeStrictOnNewOnly: "existing files are measured only, new files must comply",
	config.ModeBoyScout:        "modified files must not raise their baseline ICP (baseline not yet supported)",
	config.ModeMeasureOnly:     "report only, never blocks CI",
}

// legacyModeOptions lists every enforcement mode, each with its rule.
func legacyModeOptions() []huh.Option[string] {
	modes := config.LegacyModes()
	out := make([]huh.Option[string], 0, len(modes))
	for _, mode := range modes {
		out = append(out, huh.NewOption(mode+": "+legacyModeRules[mode], mode))
	}
	return out
}
