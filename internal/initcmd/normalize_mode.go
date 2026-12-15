package initcmd

import (
	"fmt"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// normalizeMode resolves the enforcement mode. An unknown mode is an error
// whatever the project type, so a typo never passes for the value it was
// meant to be. Greenfield then always gets strict_all (another mode is
// ignored with a warning), legacy defaults to strict_on_new_only, and
// boy_scout warns that its baseline store does not exist yet.
func normalizeMode(projectType, mode string) (string, []string, error) {
	if mode != "" && !config.IsLegacyMode(mode) {
		return "", nil, fmt.Errorf("legacy mode %q is not one of %s", mode, join(config.LegacyModes()))
	}
	if projectType == config.ProjectGreenfield {
		return greenfieldMode(mode)
	}
	if mode == "" {
		mode = config.ModeStrictOnNewOnly
	}
	if mode == config.ModeBoyScout {
		warning := fmt.Sprintf("legacy mode %s needs the baseline store, which is not supported yet", mode)
		return mode, []string{warning}, nil
	}
	return mode, nil, nil
}

// greenfieldMode is strict_all for a greenfield project, with a warning when
// another mode was asked for.
func greenfieldMode(mode string) (string, []string, error) {
	if mode == "" || mode == config.ModeStrictAll {
		return config.ModeStrictAll, nil, nil
	}
	warning := fmt.Sprintf("legacy mode %q only applies to %s projects; using %s",
		mode, config.ProjectLegacy, config.ModeStrictAll)
	return config.ModeStrictAll, []string{warning}, nil
}
