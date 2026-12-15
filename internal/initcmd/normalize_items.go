package initcmd

import (
	"fmt"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// resolveItems settles the item selection of every language: its
// ItemsByLanguage entry when non-empty, else the global Items list, else
// the language defaults. Ids must be known; duplicates are dropped.
func resolveItems(a Answers, specs []config.LanguageSpec) (map[config.Language][]config.ItemID, error) {
	out := make(map[config.Language][]config.ItemID, len(a.Languages))
	for _, lang := range a.Languages {
		spec, _ := config.FindSpec(specs, lang)
		selected, err := selectionFor(a, spec)
		if err != nil {
			return nil, err
		}
		out[lang] = selected
	}
	return out, nil
}

// selectionFor is the checked item selection of one language.
func selectionFor(a Answers, spec config.LanguageSpec) ([]config.ItemID, error) {
	selected := a.ItemsByLanguage[spec.ID]
	if len(selected) == 0 {
		selected = SeedItems(a, spec)
	}
	for _, id := range append(slices.Clone(selected), a.Items...) {
		if !config.IsItem(id) {
			return nil, fmt.Errorf("item %q is not one of %s", id, join(config.Items()))
		}
	}
	return compact(selected), nil
}
