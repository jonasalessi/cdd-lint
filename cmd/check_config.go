package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/languages"
	"github.com/jonasalessi/cdd-lint/internal/report"
)

// loadCheckConfig reads path and validates it against the registry. Errors
// end the command; warnings only reach stderr, since the run is still the
// one the user asked for.
func loadCheckConfig(c *cobra.Command, path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	issues := config.Validate(cfg, languages.Specs())
	if errs := issues.Errors(); len(errs) > 0 {
		return nil, fmt.Errorf("%s is invalid:\n%s", path, errs)
	}
	for _, warning := range issues.Warnings() {
		fmt.Fprintf(c.ErrOrStderr(), "warning: %s\n", report.EscapeControl(warning.String()))
	}
	return cfg, nil
}
