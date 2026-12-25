package cmd

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
)

// selectPaths resolves the files of the run: the staged ones when --staged
// was given, the positional arguments otherwise. Both at once is a
// contradiction the command refuses.
func selectPaths(ctx context.Context, root string, in checkInput) ([]string, error) {
	if !in.staged {
		return checkPaths(root, in.args)
	}
	if len(in.args) > 0 {
		return nil, clierror.NewInvalidUsage(
			errors.New("--staged takes no paths"),
			"Drop the paths, or drop `--staged`.",
		)
	}
	return stagedPaths(ctx, root)
}

// checkPaths turns the paths given on the command line, relative to the
// working directory, into slash-separated paths relative to root. An
// argument may carry several paths separated by commas, so a plugin can
// hand over every changed file as one argument. A path outside root is an
// error: the run resolves limits and internal coupling against root, so a
// file elsewhere has no limit to be compared with.
func checkPaths(root string, args []string) ([]string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, arg := range splitPaths(args) {
		abs, err := filepath.Abs(arg)
		if err != nil {
			return nil, err
		}
		rel, ok := relativeTo(absRoot, abs)
		if !ok {
			return nil, clierror.NewInvalidUsage(
				fmt.Errorf("%s is outside %s, the directory of the configuration", arg, root),
				"Name paths under that directory, or pass the `--config` of the project that holds them.")
		}
		paths = append(paths, filepath.ToSlash(rel))
	}
	return paths, nil
}

// splitPaths expands comma-separated arguments into one path each, dropping
// the empty entries a trailing comma or doubled separator leaves behind.
func splitPaths(args []string) []string {
	var out []string
	for _, arg := range args {
		for p := range strings.SplitSeq(arg, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}
