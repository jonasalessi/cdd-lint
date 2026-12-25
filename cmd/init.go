package cmd

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/languages"
	"github.com/jonasalessi/cdd-lint/internal/prompt"
)

// exitCtrlC is the conventional exit code for a run ended by ctrl-c.
const exitCtrlC = 130

// initOptions collects every flag of "cdd init".
type initOptions struct {
	force             bool
	languages         []string
	projectType       string
	legacyMode        string
	limit             int
	items             []string
	points            []string
	packages          []string
	noDefaultExcludes bool
	timeout           time.Duration
	scanTimeout       time.Duration
	yes               bool
	output            string
}

// newInitCmd builds "cdd init" and binds its flags to one initOptions.
func newInitCmd() *cobra.Command {
	opts := &initOptions{}
	specs := languages.Specs()
	c := &cobra.Command{
		Use:   "init",
		Short: "Create a cdd.config.yaml for this project",
		Long: `init writes the configuration file that the other cdd commands read.

It walks through the first two steps of CDD (docs/cdd.md, section 3):

  1. Pick the ICP items the team agrees to count, and their points.
  2. Pick the ICP limit a code unit may not exceed, calibrated on whether the
     project is greenfield (7-14, default 7) or legacy (20-40, default 25).

Each detected language starts from the template of its language:
its unit setting, items, test globs, test limit and excludes. A mixed project
gets one section per language, and tests and exclude hold the globs of every
language.

Without flags the command asks each question interactively; the item
question is asked once per selected language, offering only the items that
language supports. Every answer can also be given as a flag, and --yes skips
the questions entirely.`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return runInit(c, opts, specs)
		},
	}
	f := c.Flags()
	f.BoolVar(&opts.force, "force", false, "overwrite an existing configuration file")
	f.StringSliceVar(&opts.languages, "languages", nil, "languages to configure ("+languageList(specs)+")")
	f.StringVar(&opts.projectType, "project-type", "", "greenfield or legacy")
	f.StringVar(&opts.legacyMode, "legacy-mode", "", "enforcement mode for legacy projects")
	f.IntVar(&opts.limit, "limit", 0, "ICP limit applied to every language (0 = default for the project type)")
	f.StringSliceVar(&opts.items, "items", nil, "item ids to count instead of each language's template items")
	f.StringSliceVar(&opts.points, "points", nil, "item points override as id=value (repeatable)")
	f.StringSliceVar(&opts.packages, "packages", nil, "package prefixes considered internal to the project")
	f.BoolVar(&opts.noDefaultExcludes, "no-default-excludes", false, "do not exclude generated code and build output")
	f.DurationVar(&opts.timeout, "timeout", config.DefaultTimeout(), "analysis time budget written to the file")
	f.DurationVar(
		&opts.scanTimeout,
		"scan-timeout",
		config.DefaultScanTimeout(),
		"time budget for detecting languages and packages",
	)
	f.BoolVar(&opts.yes, "yes", false, "skip every prompt and use defaults or flags")
	f.StringVar(&opts.output, "output", "", "write the file here instead of --config")
	return c
}

// languageList joins the spec ids for the flag help.
func languageList(specs []config.LanguageSpec) string {
	ids := config.LanguageIDs(specs)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = string(id)
	}
	return strings.Join(parts, ", ")
}

// runInit implements cdd init: check the flags, guard the target file,
// detect defaults, ask for the rest, then build and write the
// configuration.
func runInit(c *cobra.Command, opts *initOptions, specs []config.LanguageSpec) error {
	given, err := flagAnswers(opts, specs)
	if err != nil {
		return usageError(c, err)
	}
	path := opts.output
	if path == "" {
		path = configPath
	}
	interactive := !opts.yes && term.IsTerminal(int(os.Stdin.Fd()))
	force, done, err := guardExisting(c, path, opts.force, interactive)
	if err != nil || done {
		return err
	}
	answers, err := initAnswers(c, given, opts.scanTimeout, specs, interactive)
	if err != nil {
		return err
	}
	return writeConfig(c, answers, specs, configTarget{path: path, force: force})
}

// interviewError turns a ctrl-c during a prompt into the conventional exit
// code and passes any other error on.
func interviewError(err error) error {
	if errors.Is(err, prompt.ErrAborted) {
		return exitCodeError{code: exitCtrlC}
	}
	return err
}
