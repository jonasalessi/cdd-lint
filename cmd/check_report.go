package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/report"
)

// emitReport renders the run where the reporter points and prints the
// receipt when that was a file.
func emitReport(c *cobra.Command, r config.Reporter, res analyze.RunResult, opts report.Options) error {
	path, err := report.Emit(c.OutOrStdout(), r, res, opts)
	if err != nil {
		return err
	}
	if path != "" {
		fmt.Fprintf(c.OutOrStdout(), "Report written to %s\n", report.EscapeControl(path))
	}
	return nil
}

// outcomeExit turns a reported run into the command's exit code: the
// timeout code, after naming the timeout on stderr, when runErr cut the
// analysis short, the violation outcome otherwise.
func outcomeExit(c *cobra.Command, res analyze.RunResult, runErr error) error {
	if runErr != nil {
		printError(c.ErrOrStderr(), clierror.NewAnalysisTimeout(runErr))
		return exitCodeError{code: exitTimeout}
	}
	return violationExit(res)
}

// violationExit turns the finalized blocking outcome into the command's exit
// code. The report is already out, so a blocking run only carries the code.
func violationExit(res analyze.RunResult) error {
	if res.Blocked {
		return exitCodeError{code: exitViolations}
	}
	return nil
}
