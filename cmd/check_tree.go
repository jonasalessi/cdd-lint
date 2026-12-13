package cmd

import (
	"errors"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/languages"
)

// runTreeCheck implements cdd check outside hook mode: load the
// configuration, analyze the tree it governs, or the paths under it, report
// the outcome and turn it into an exit code. A staged run with nothing to
// analyze ends silently.
func runTreeCheck(c *cobra.Command, path string, in checkInput) error {
	root := filepath.Dir(path)
	paths, err := selectPaths(c.Context(), root, in)
	if err != nil {
		return err
	}
	if in.staged && len(paths) == 0 {
		return nil
	}
	cfg, err := loadCheckConfig(c, path)
	if err != nil {
		return err
	}
	if in.format != "" {
		cfg.Reporter.Format = in.format
	}
	return analyzeAndReport(c, analyze.Request{
		Root:          root,
		Config:        cfg,
		Languages:     languages.All(),
		Paths:         paths,
		SkipUnclaimed: in.staged,
	}, in)
}

// analyzeAndReport runs the analysis req asks for, reports it where the
// configuration points and turns the outcome into the exit code. A staged
// run whose files no language claims ends silently.
func analyzeAndReport(c *cobra.Command, req analyze.Request, in checkInput) error {
	res, runErr := analyze.Run(c.Context(), req)
	if runErr != nil && !errors.Is(runErr, analyze.ErrTimeout) {
		return runErr
	}
	if in.staged && runErr == nil && len(res.Files) == 0 {
		return nil
	}
	if err := emitReport(c, req.Config.Reporter, res, in.opts); err != nil {
		return err
	}
	return outcomeExit(c, res, runErr)
}
