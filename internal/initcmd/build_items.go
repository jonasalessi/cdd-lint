package initcmd

import "github.com/jonasalessi/cdd-lint/internal/config"

// itemsByLanguage resolves the item settings of every language: the
// selected items it supports, at their default points unless overridden.
func itemsByLanguage(
	a Answers,
	specs []config.LanguageSpec,
) (map[config.Language]map[config.ItemID]config.ItemSetting, error) {
	out := make(map[config.Language]map[config.ItemID]config.ItemSetting, len(a.Languages))
	for _, lang := range a.Languages {
		spec, _ := config.FindSpec(specs, lang)
		settings := languageItems(spec, a.ItemsByLanguage[lang], a.Points)
		if len(settings) == 0 {
			return nil, ErrNoItems{Language: lang}
		}
		out[lang] = settings
	}
	return out, nil
}

// languageItems sets every selected item the language supports.
func languageItems(
	spec config.LanguageSpec,
	selected []config.ItemID,
	points map[config.ItemID]int,
) map[config.ItemID]config.ItemSetting {
	out := map[config.ItemID]config.ItemSetting{}
	for _, id := range selected {
		if spec.Supports(id) {
			out[id] = itemSetting(spec, id, points)
		}
	}
	return out
}

// itemSetting is the default setting of id for the language, 1 point on
// both sides when the defaults leave it out, with the points override.
func itemSetting(spec config.LanguageSpec, id config.ItemID, points map[config.ItemID]int) config.ItemSetting {
	setting, ok := spec.Defaults.Items[id]
	if !ok {
		setting = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	if p, ok := points[id]; ok {
		setting.Points = p
	}
	return setting
}
