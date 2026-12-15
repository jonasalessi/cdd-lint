package initcmd

import (
	"fmt"
	"slices"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// normalize fills every defaulted field and validates the answers against
// the vocabulary.
func normalize(a Answers, specs []config.LanguageSpec) (Answers, []string, error) {
	langs, err := normalizeLanguages(a.Languages, specs)
	if err != nil {
		return a, nil, err
	}
	a.Languages = langs
	if a.ProjectType == "" {
		a.ProjectType = config.ProjectGreenfield
	}
	if !config.IsProjectType(a.ProjectType) {
		return a, nil, fmt.Errorf("project type %q is not one of %s", a.ProjectType, join(config.ProjectTypes()))
	}
	return normalizeSettings(a, specs)
}

// normalizeSettings resolves the mode, the limit, the items and the
// packages once the languages and the project type are known.
func normalizeSettings(a Answers, specs []config.LanguageSpec) (Answers, []string, error) {
	mode, warnings, err := normalizeMode(a.ProjectType, a.LegacyMode)
	if err != nil {
		return a, nil, err
	}
	a.LegacyMode = mode
	limit, limitWarnings, err := normalizeLimit(a, specs)
	if err != nil {
		return a, nil, err
	}
	a.Limit = limit
	if a.ItemsByLanguage, err = resolveItems(a, specs); err != nil {
		return a, nil, err
	}
	if err := checkPoints(a); err != nil {
		return a, nil, err
	}
	if a.Timeout, err = normalizeTimeout(a); err != nil {
		return a, nil, err
	}
	a.Packages = resolvePackages(a, specs)
	return a, append(warnings, limitWarnings...), nil
}

// normalizeLanguages requires at least one known language and drops
// duplicates, keeping the given order.
func normalizeLanguages(langs []config.Language, specs []config.LanguageSpec) ([]config.Language, error) {
	known := config.LanguageIDs(specs)
	if len(langs) == 0 {
		return nil, fmt.Errorf("at least one language is required; known ids: %s", join(known))
	}
	for _, lang := range langs {
		if !slices.Contains(known, lang) {
			return nil, fmt.Errorf("language %q is not one of %s", lang, join(known))
		}
	}
	return compact(langs), nil
}

// normalizeTimeout resolves the analysis budget: 0 becomes the default and
// a negative value is an error.
func normalizeTimeout(a Answers) (time.Duration, error) {
	if a.Timeout == 0 {
		return config.DefaultTimeout(), nil
	}
	if a.Timeout < 0 {
		return 0, fmt.Errorf("timeout %s must not be negative", a.Timeout)
	}
	return a.Timeout, nil
}
