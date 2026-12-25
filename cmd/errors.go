package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/git"
	"github.com/jonasalessi/cdd-lint/internal/report"
)

// printError writes err to stderr. A cataloged failure comes with its hint
// and its reference. The first line always starts with "cdd: ", which the
// editor plugins look for.
func printError(stderr io.Writer, err error) {
	text := err.Error()
	if known, ok := errors.AsType[*clierror.Error](err); ok {
		text = known.Text()
	}
	fmt.Fprintf(stderr, "cdd: %s\n", report.EscapeControlMultiline(text))
}

// cataloged gives a failure that any command can run into its entry in the
// catalog. An error that has one already, or that has none, is returned as
// it is.
func cataloged(err error) error {
	if _, known := errors.AsType[*clierror.Error](err); known {
		return err
	}
	if errors.Is(err, fs.ErrPermission) {
		return clierror.NewPermissionDenied(err)
	}
	if errors.Is(err, git.ErrNotRepository) {
		return clierror.NewNotRepository(err)
	}
	return err
}

// usageError reports flags or arguments that c cannot accept.
func usageError(c *cobra.Command, err error) error {
	return clierror.NewInvalidUsage(err, fmt.Sprintf("Run `%s --help` to see its flags.", c.CommandPath()))
}

// writeFailureDocument puts err on stdout in the format that --format asked
// ran for, so a reader of the report always finds a document. The console
// format has none, since stderr already shows the message, and a command
// without the flag writes nothing.
func writeFailureDocument(ran *cobra.Command, args []string, err error) error {
	if ran.Flags().Lookup(formatFlag) == nil {
		return nil
	}
	format := askedFormat(ran.Flags(), args)
	if format == config.FormatConsole || !config.IsReporterFormat(format) {
		return nil
	}
	return report.WriteFailure(ran.OutOrStdout(), format, failureOf(err))
}

// askedFormat is the last value of --format in args. The flag itself does
// not hold it when an unusable flag came first, since the command stops
// reading there. This reads on past every such flag.
func askedFormat(flags *pflag.FlagSet, args []string) string {
	format := ""
	flags.ParseErrorsAllowlist.UnknownFlags = true
	err := flags.ParseAll(args, func(f *pflag.Flag, value string) error {
		if f.Name == formatFlag {
			format = value
		}
		return nil
	})
	if bad, ok := errors.AsType[*pflag.InvalidSyntaxError](err); ok {
		rest := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return arg == bad.GetSpecifiedFlag() })
		return askedFormat(flags, rest)
	}
	return format
}

// failureOf is the document of err.
func failureOf(err error) report.Failure {
	known, ok := errors.AsType[*clierror.Error](err)
	if !ok {
		return report.Failure{Message: err.Error()}
	}
	return report.Failure{
		Code:    known.Def.Code,
		Title:   known.Def.Title,
		Message: known.Message,
		Hint:    known.Hint,
		DocsURL: known.Def.DocsURL(),
	}
}
