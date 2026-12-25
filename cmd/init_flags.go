package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// flagAnswers reads the answers the flags of "cdd init" already give and
// rejects a value no project could accept.
func flagAnswers(opts *initOptions, specs []config.LanguageSpec) (initcmd.Answers, error) {
	points, err := parsePointsFlags(opts.points)
	if err != nil {
		return initcmd.Answers{}, err
	}
	a := initcmd.Answers{
		Languages:       toLanguages(opts.languages),
		ProjectType:     opts.projectType,
		LegacyMode:      opts.legacyMode,
		Limit:           opts.limit,
		Items:           toItems(opts.items),
		Points:          points,
		Packages:        opts.packages,
		DefaultExcludes: !opts.noDefaultExcludes,
		Timeout:         opts.timeout,
	}
	return a, initcmd.CheckValues(a, specs)
}

// toLanguages converts the --languages values, trimming stray spaces.
func toLanguages(ids []string) []config.Language {
	return trimmedIDs[config.Language](ids)
}

// toItems converts the --items values, trimming stray spaces.
func toItems(ids []string) []config.ItemID {
	return trimmedIDs[config.ItemID](ids)
}

// trimmedIDs trims every value and drops the empty ones.
func trimmedIDs[T ~string](ids []string) []T {
	var out []T
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, T(id))
		}
	}
	return out
}

// parsePointsFlags turns --points id=value pairs into the override map.
func parsePointsFlags(pairs []string) (map[config.ItemID]int, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[config.ItemID]int, len(pairs))
	for _, pair := range pairs {
		id, points, err := parsePointsFlag(pair)
		if err != nil {
			return nil, err
		}
		out[id] = points
	}
	return out, nil
}

// parsePointsFlag reads one id=value pair; the value is a whole number.
func parsePointsFlag(pair string) (config.ItemID, int, error) {
	id, raw, ok := strings.Cut(pair, "=")
	if !ok {
		return "", 0, fmt.Errorf("--points %q: expected id=value", pair)
	}
	points, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return "", 0, fmt.Errorf("--points %q: %q is not a whole number", pair, raw)
	}
	return config.ItemID(strings.TrimSpace(id)), points, nil
}
