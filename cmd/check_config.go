package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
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
		return nil, configLoadError(path, err)
	}
	issues := config.Validate(cfg, languages.Specs())
	if errs := issues.Errors(); len(errs) > 0 {
		return nil, clierror.NewConfigInvalid(fmt.Sprintf("%s\n%s", path, errs), nil)
	}
	for _, warning := range issues.Warnings() {
		fmt.Fprintf(c.ErrOrStderr(), "warning: %s\n", report.EscapeControl(warning.String()))
	}
	return cfg, nil
}

// configLoadError catalogs why the configuration at path could not be
// loaded. A failure to read it that has no entry is passed on.
func configLoadError(path string, err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return clierror.NewConfigNotFound(path, err)
	}
	if old, ok := errors.AsType[config.VersionError](err); ok {
		return clierror.NewConfigOutdated(path+": "+old.Reason(), "Run "+old.Remedy()+".", err)
	}
	if parse, ok := errors.AsType[*config.ParseError](err); ok {
		return clierror.NewConfigInvalid(parse.Detail(), err)
	}
	return err
}
