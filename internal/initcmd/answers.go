// Package initcmd is the UI-agnostic core of cdd init: it turns interview
// answers into a validated configuration and writes it atomically. Every
// default and coupling rule of the command lives here, so both the prompt
// flow and the flags stay thin.
package initcmd

import (
	"slices"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Answers collects everything the interview or the flags decide. The zero
// value of a field means "use the default": Build fills it in.
type Answers struct {
	// Languages to configure; at least one is required.
	Languages []config.Language
	// ProjectType is greenfield or legacy; "" means greenfield.
	ProjectType string
	// LegacyMode is the enforcement mode; "" means the default for
	// ProjectType.
	LegacyMode string
	// Limit is the ICP limit for every language; 0 means the language
	// default for a greenfield project and config.DefaultLimit for legacy.
	Limit int
	// Items narrows every language to these item ids; nil keeps each
	// language's default items.
	Items []config.ItemID
	// ItemsByLanguage is the per-language selection made by the interview.
	// A language missing from the map falls back to Items or its defaults.
	ItemsByLanguage map[config.Language][]config.ItemID
	// Points overrides the points of selected items.
	Points map[config.ItemID]int
	// Packages are the internal package prefixes.
	Packages []string
	// PackagesByLanguage is the per-language prefix list made by the
	// interview or detection; Build merges it with Packages.
	PackagesByLanguage map[config.Language][]string
	// DefaultExcludes adds each language's default excludes when true.
	DefaultExcludes bool
	// Timeout is the analysis budget; 0 means config.DefaultTimeout().
	Timeout time.Duration
}

// SeedItems returns the item ids the interview pre-checks for spec: the
// global Items list when given, otherwise the language's default items,
// filtered to what the language supports, in the language's order.
func SeedItems(a Answers, spec config.LanguageSpec) []config.ItemID {
	var out []config.ItemID
	for _, id := range spec.Items {
		if seeded(a.Items, spec, id) {
			out = append(out, id)
		}
	}
	return out
}

func seeded(items []config.ItemID, spec config.LanguageSpec, id config.ItemID) bool {
	if len(items) == 0 {
		_, ok := spec.Defaults.Items[id]
		return ok
	}
	return slices.Contains(items, id)
}

// SeedPackages returns the prefixes the interview pre-fills for lang: the
// language's own detected or given list when one exists, otherwise the flat
// Packages list.
func SeedPackages(a Answers, lang config.Language) []string {
	if a.PackagesByLanguage != nil {
		return a.PackagesByLanguage[lang]
	}
	return a.Packages
}
