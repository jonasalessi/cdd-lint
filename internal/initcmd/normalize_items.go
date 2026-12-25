package initcmd

import "github.com/jonasalessi/cdd-lint/internal/config"

// resolveItems settles the item selection of every language: its
// ItemsByLanguage entry when non-empty, else the global Items list, else
// the language defaults. Duplicates are dropped.
func resolveItems(a Answers, specs []config.LanguageSpec) map[config.Language][]config.ItemID {
	out := make(map[config.Language][]config.ItemID, len(a.Languages))
	for _, lang := range a.Languages {
		spec, _ := config.FindSpec(specs, lang)
		out[lang] = selectionFor(a, spec)
	}
	return out
}

// selectionFor is the item selection of one language.
func selectionFor(a Answers, spec config.LanguageSpec) []config.ItemID {
	selected := a.ItemsByLanguage[spec.ID]
	if len(selected) == 0 {
		selected = SeedItems(a, spec)
	}
	return compact(selected)
}
