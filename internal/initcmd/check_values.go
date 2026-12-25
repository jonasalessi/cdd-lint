package initcmd

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// CheckValues rejects an answer that no project could accept, such as an
// unknown id. An answer that is still open passes, so the flags can be
// checked before the project is scanned or a question is asked.
func CheckValues(a Answers, specs []config.LanguageSpec) error {
	return cmp.Or(
		checkLanguages(a.Languages, config.LanguageIDs(specs)),
		checkProjectType(a.ProjectType),
		checkMode(a.LegacyMode),
		checkLimit(a.Limit),
		checkItems(a),
		checkPointValues(a.Points),
		checkTimeout(a.Timeout),
	)
}

func checkLanguages(langs, known []config.Language) error {
	for _, lang := range langs {
		if !slices.Contains(known, lang) {
			return fmt.Errorf("language %q is not one of %s", lang, join(known))
		}
	}
	return nil
}

func checkProjectType(projectType string) error {
	if projectType == "" || config.IsProjectType(projectType) {
		return nil
	}
	return fmt.Errorf("project type %q is not one of %s", projectType, join(config.ProjectTypes()))
}

// checkMode rejects an unknown mode whatever the project type, so a typo
// never passes for the value it was meant to be.
func checkMode(mode string) error {
	if mode == "" || config.IsLegacyMode(mode) {
		return nil
	}
	return fmt.Errorf("legacy mode %q is not one of %s", mode, join(config.LegacyModes()))
}

func checkLimit(limit int) error {
	if limit < 0 {
		return fmt.Errorf("limit %d must be at least 1", limit)
	}
	return nil
}

// checkItems looks at the global list and at every per-language selection.
func checkItems(a Answers) error {
	ids := slices.Clone(a.Items)
	for _, lang := range a.Languages {
		ids = append(ids, a.ItemsByLanguage[lang]...)
	}
	for _, id := range ids {
		if !config.IsItem(id) {
			return fmt.Errorf("item %q is not one of %s", id, join(config.Items()))
		}
	}
	return nil
}

func checkPointValues(points map[config.ItemID]int) error {
	for _, id := range sortedKeys(points) {
		if !config.IsItem(id) {
			return fmt.Errorf("points for unknown item %q; known ids: %s", id, join(config.Items()))
		}
		if p := points[id]; p < 0 {
			return fmt.Errorf("points %d for %s must be 0 or more", p, id)
		}
	}
	return nil
}

func checkTimeout(timeout time.Duration) error {
	if timeout < 0 {
		return fmt.Errorf("timeout %s must not be negative", timeout)
	}
	return nil
}
