package initcmd

import (
	"fmt"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// normalizeLimit resolves the ICP limit: 0 becomes the default, and a value
// outside the recommended band is accepted with a warning.
func normalizeLimit(a Answers, specs []config.LanguageSpec) (int, []string) {
	limit := a.Limit
	if limit == 0 {
		limit = defaultLimit(a, specs)
	}
	lo, hi := config.LimitBand(a.ProjectType)
	if limit < lo || limit > hi {
		return limit, []string{fmt.Sprintf("limit %d is outside the %s band %d-%d", limit, a.ProjectType, lo, hi)}
	}
	return limit, nil
}

// defaultLimit is the template limit of the first language for a
// greenfield project, and config.DefaultLimit otherwise.
func defaultLimit(a Answers, specs []config.LanguageSpec) int {
	spec, _ := config.FindSpec(specs, a.Languages[0])
	if a.ProjectType == config.ProjectGreenfield && spec.Defaults.Limit > 0 {
		return spec.Defaults.Limit
	}
	return config.DefaultLimit(a.ProjectType)
}
