package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/report"
)

// Exit codes of "cdd check". Anything the command cannot do at all — a
// missing configuration, an unusable flag — leaves through the root command
// as exit code 1.
const (
	// exitViolations reports that at least one unit is above its limit and
	// the configured enforcement blocks on it.
	exitViolations = 1
	// exitTimeout reports that the time budget elapsed; the report printed
	// before it covers the files that were analyzed in time.
	exitTimeout = 2
)

// formatFlag is the flag that names the format of the report, and of the
// error document when there is no report.
const formatFlag = "format"

// checkInput is what the flags and arguments of one "cdd check" ask for.
type checkInput struct {
	// args are the positional paths, empty for the whole tree.
	args []string
	// format overrides the configured reporter format when not empty.
	format string
	// staged replaces args with the files staged in git.
	staged bool
	opts   report.Options
}

// newCheckCmd builds "cdd check" and gathers its flags into one checkInput.
func newCheckCmd() *cobra.Command {
	var all, explain, staged bool
	var format string
	c := &cobra.Command{
		Use:   "check [path...]",
		Short: "Measure the project and compare every unit with its limit",
		Long: `check runs the last two steps of CDD (docs/cdd.md, section 3):

  4. Compute the ICPs of every code unit the configured languages claim.
  5. Evaluate each unit against the ICP limit its file resolves to.

It reads the configuration named by --config (cdd.config.yaml by default) and
analyzes the tree rooted at that file's directory, so a configuration in a
subdirectory measures that subdirectory alone.

Paths narrow the run to the named files and directories, resolved from the
working directory. Several paths may share one argument separated by commas.
They must lie under the configuration's directory, since limits and internal
coupling are resolved against it. A named file must belong to a configured
language and pass the include/exclude patterns, so a plugin can re-check the
files that were just saved:

  cdd check src/order/service.ts,src/order/repository.ts --explain --format json

The report lists the units above their limit; --all lists every measured unit.
The summary counts the whole run either way.

--explain details whatever is listed, adding every counted construct with its
position and the ICPs it contributed, so an editor plugin can turn the json
report into inline hints.

--format renders the report in the given format instead of the configured
reporter.format. The destination still comes from the configuration, so a
configured outputFile keeps receiving the report. When the command fails
before it has a report, json, xml and markdown also put the error on stdout
in that format; the message on stderr stays the same.

--staged analyzes the files staged in git instead of the named paths, which
is what the pre-commit hook of "cdd hook git" runs. Staged files outside the
configuration's directory, files no configured language claims and files
the patterns exclude are left out, and when nothing remains the command
prints nothing and exits 0. The working-tree content is analyzed, so a
partially staged file is judged on edits that are not in the commit.

Exit codes:

  0  no unit is above its limit, or the enforcement only reports them
  1  a unit is above its limit and the enforcement blocks on it, the
     configuration could not be read or is invalid, a measured file could
     not be read, or the command was used wrongly
  2  the timeout elapsed; the printed report covers the files analyzed in time`,
		Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error {
			return runCheck(c, configPath, checkInput{
				args: args, format: format, staged: staged,
				opts: report.Options{All: all, Explain: explain},
			})
		},
	}
	c.Flags().BoolVar(&all, "all", false, "list every unit, not only the ones over their limit")
	c.Flags().BoolVar(&staged, "staged", false, "analyze the files staged in git instead of the named paths")
	c.Flags().BoolVar(&explain, "explain", false, "list every counted construct with its position and ICPs")
	c.Flags().StringVar(&format, formatFlag, "",
		"report format, overriding reporter.format: "+strings.Join(config.ReporterFormats(), ", "))
	return c
}

// runCheck implements cdd check: reject an unusable --format, then run the
// tree check.
func runCheck(c *cobra.Command, path string, in checkInput) error {
	if err := validateFormat(in.format); err != nil {
		return usageError(c, err)
	}
	return runTreeCheck(c, path, in)
}

// validateFormat rejects a --format value the reporter cannot render. An
// empty value means the flag was not given. The check runs before the
// configuration is read, so a typo fails fast instead of after the analysis.
func validateFormat(format string) error {
	if format == "" || config.IsReporterFormat(format) {
		return nil
	}
	return fmt.Errorf("--format: %q is not one of %s", format, strings.Join(config.ReporterFormats(), ", "))
}
