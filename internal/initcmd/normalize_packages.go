package initcmd

import (
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// resolvePackages merges the flat prefix list with the per-language lists of
// the selected languages, deduplicated in specs order.
func resolvePackages(a Answers, specs []config.LanguageSpec) []string {
	merged := slices.Clone(a.Packages)
	for _, spec := range specs {
		if slices.Contains(a.Languages, spec.ID) {
			merged = append(merged, a.PackagesByLanguage[spec.ID]...)
		}
	}
	return cleanList(merged)
}
