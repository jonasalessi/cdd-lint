package initcmd

import (
	"fmt"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// checkPointsAreUsed rejects an override for an item no language selected.
func checkPointsAreUsed(a Answers) error {
	for _, id := range sortedKeys(a.Points) {
		if !selectedAnywhere(a.ItemsByLanguage, id) {
			return fmt.Errorf("points for item %q, which no selected language counts", id)
		}
	}
	return nil
}

// selectedAnywhere reports whether any language selected id.
func selectedAnywhere(byLang map[config.Language][]config.ItemID, id config.ItemID) bool {
	for _, selected := range byLang {
		if slices.Contains(selected, id) {
			return true
		}
	}
	return false
}

// sortedKeys lists the item ids of m in sorted order.
func sortedKeys(m map[config.ItemID]int) []config.ItemID {
	out := make([]config.ItemID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}
