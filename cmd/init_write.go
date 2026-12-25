package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
	"github.com/jonasalessi/cdd-lint/internal/languages"
	"github.com/jonasalessi/cdd-lint/internal/report"
)

// configTarget is the file cdd init writes and whether it may replace one
// that is already there.
type configTarget struct {
	path  string
	force bool
}

// writeConfig runs the use case tail: build, report warnings, write, and
// print the one-line receipt.
func writeConfig(c *cobra.Command, a initcmd.Answers, specs []config.LanguageSpec, target configTarget) error {
	cfg, warnings, err := initcmd.Build(a, specs)
	if errors.Is(err, initcmd.ErrInternal) {
		return err
	}
	if err != nil {
		return usageError(c, err)
	}
	warnings = append(warnings, unavailableAnalyzerWarnings(cfg, languages.All())...)
	for _, warning := range warnings {
		fmt.Fprintf(c.ErrOrStderr(), "warning: %s\n", report.EscapeControl(warning))
	}
	if err := initcmd.Write(cfg, specs, target.path, target.force); err != nil {
		if errors.Is(err, initcmd.ErrExists) {
			return clierror.NewConfigExists(target.path, err)
		}
		return err
	}
	fmt.Fprintln(c.OutOrStdout(), summary(report.EscapeControl(target.path), cfg, specs))
	return nil
}

// unavailableAnalyzerWarnings reports configured registry entries cdd can
// detect and render but cannot analyze yet.
func unavailableAnalyzerWarnings(cfg *config.Config, registry []analyze.Language) []string {
	var warnings []string
	for _, lang := range registry {
		if _, configured := cfg.Items[lang.Spec.ID]; configured && lang.NewAnalyzer == nil {
			warnings = append(warnings, fmt.Sprintf("no analyzer for %s yet", lang.Spec.ID))
		}
	}
	return warnings
}
