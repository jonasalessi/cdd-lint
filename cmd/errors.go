package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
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
