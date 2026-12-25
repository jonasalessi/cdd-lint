package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
	"github.com/jonasalessi/cdd-lint/internal/prompt"
)

// guardExisting decides what happens when path is already there. done means
// the user declined the overwrite and the command ends successfully.
func guardExisting(c *cobra.Command, path string, force, interactive bool) (effectiveForce, done bool, err error) {
	if force {
		return true, false, nil
	}
	exists, err := fileExists(path)
	if err != nil || !exists {
		return false, false, err
	}
	if !interactive {
		return false, false, clierror.NewConfigExists(path, initcmd.ErrExists)
	}
	return confirmOverwrite(c, path)
}

// fileExists reports whether path is there; an error other than a missing
// file is passed on.
func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// confirmOverwrite asks whether the file at path may be replaced.
func confirmOverwrite(c *cobra.Command, path string) (effectiveForce, done bool, err error) {
	overwrite, err := prompt.ConfirmOverwrite(path)
	return overwriteAnswer(c, overwrite, err)
}

// overwriteAnswer acts on the answer to the overwrite question: a yes forces
// the write, a no ends the command successfully without writing anything,
// and a ctrl-c ends it with the conventional exit code.
func overwriteAnswer(c *cobra.Command, overwrite bool, askErr error) (effectiveForce, done bool, err error) {
	if askErr != nil {
		return false, false, interviewError(askErr)
	}
	if !overwrite {
		fmt.Fprintln(c.OutOrStdout(), "aborted")
		return false, true, nil
	}
	return true, false, nil
}
