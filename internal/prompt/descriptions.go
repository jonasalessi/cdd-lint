package prompt

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// truncatedNotice tells that the language scan stopped after elapsed.
func truncatedNotice(elapsed time.Duration) string {
	return fmt.Sprintf("scan stopped after %s, tick anything missing", elapsed.Round(time.Millisecond))
}

// packagesHintFor shows the prefix format of the language.
func packagesHintFor(spec config.LanguageSpec) string {
	base := "Comma-separated prefixes counted as internal coupling"
	if spec.PackageExample == "" {
		return base
	}
	return base + ", e.g. " + spec.PackageExample
}

// excludesDescription lists the globs a yes answer writes for the selected
// languages, deduplicated in specs order.
func excludesDescription(langs []config.Language, specs []config.LanguageSpec) string {
	var globs []string
	seen := map[string]bool{}
	for _, spec := range specs {
		if !slices.Contains(langs, spec.ID) {
			continue
		}
		for _, glob := range spec.Defaults.Exclude {
			if !seen[glob] {
				seen[glob] = true
				globs = append(globs, glob)
			}
		}
	}
	if len(globs) == 0 {
		return ""
	}
	return "Will exclude: " + strings.Join(globs, ", ")
}

// limitPlaceholder shows the default limit of the chosen project type.
func limitPlaceholder(projectType string) string {
	return strconv.Itoa(config.DefaultLimit(projectType))
}

// limitDescription shows the recommended band and, for a value outside it,
// an inline warning that does not block the input.
func limitDescription(projectType, raw string) string {
	lo, hi := config.LimitBand(projectType)
	base := fmt.Sprintf("Recommended %s band: %d-%d (empty keeps the default %d)",
		projectType, lo, hi, config.DefaultLimit(projectType))
	limit, err := strconv.Atoi(strings.TrimSpace(raw))
	if err == nil && (limit < lo || limit > hi) {
		return fmt.Sprintf("%s. Warning: %d is outside the band, accepted anyway", base, limit)
	}
	return base
}
