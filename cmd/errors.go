package cmd

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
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

// usageError reports flags or arguments that c cannot accept.
func usageError(c *cobra.Command, err error) error {
	return clierror.NewInvalidUsage(err, fmt.Sprintf("Run `%s --help` to see its flags.", c.CommandPath()))
}
