package cmd

import (
	"fmt"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// summary is the receipt printed after a successful write, e.g.
// "Created cdd.config.yaml — languages: go · project: greenfield · limit: 7 · items: 7".
func summary(path string, cfg *config.Config, specs []config.LanguageSpec) string {
	langs, limit, items := configuredSummary(cfg, specs)
	return fmt.Sprintf("Created %s — languages: %s · project: %s · limit: %d · items: %d",
		path, strings.Join(langs, ", "), cfg.ProjectType, limit, items)
}

// configuredSummary lists the configured languages in registry order, the
// limit of the last one and how many distinct items they count.
func configuredSummary(cfg *config.Config, specs []config.LanguageSpec) (langs []string, limit, items int) {
	ids := map[config.ItemID]bool{}
	for _, spec := range specs {
		if patterns, ok := cfg.Items[spec.ID]; ok {
			langs = append(langs, string(spec.ID))
			addItemIDs(ids, patterns[0].Items)
			limit = cfg.ICPLimits[spec.ID][0].Limit
		}
	}
	return langs, limit, len(ids)
}

// addItemIDs adds the ids of items to the set ids.
func addItemIDs(ids map[config.ItemID]bool, items map[config.ItemID]config.ItemSetting) {
	for id := range items {
		ids[id] = true
	}
}
