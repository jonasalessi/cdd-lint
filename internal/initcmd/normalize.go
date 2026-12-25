package initcmd

import (
	"fmt"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// normalize fills every defaulted field and validates the answers against
// the vocabulary.
func normalize(a Answers, specs []config.LanguageSpec) (Answers, []string, error) {
	if len(a.Languages) == 0 {
		return a, nil, fmt.Errorf("at least one language is required; known ids: %s", join(config.LanguageIDs(specs)))
	}
	if err := CheckValues(a, specs); err != nil {
		return a, nil, err
	}
	a.Languages = compact(a.Languages)
	if a.ProjectType == "" {
		a.ProjectType = config.ProjectGreenfield
	}
	return normalizeSettings(a, specs)
}

// normalizeSettings resolves the mode, the limit, the items and the
// packages once the languages and the project type are known.
func normalizeSettings(a Answers, specs []config.LanguageSpec) (Answers, []string, error) {
	mode, warnings := normalizeMode(a.ProjectType, a.LegacyMode)
	a.LegacyMode = mode
	limit, limitWarnings := normalizeLimit(a, specs)
	a.Limit = limit
	a.ItemsByLanguage = resolveItems(a, specs)
	if err := checkPointsAreUsed(a); err != nil {
		return a, nil, err
	}
	if a.Timeout == 0 {
		a.Timeout = config.DefaultTimeout()
	}
	a.Packages = resolvePackages(a, specs)
	return a, append(warnings, limitWarnings...), nil
}
