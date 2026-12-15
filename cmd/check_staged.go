package cmd

import (
	"context"
	"path/filepath"

	"github.com/jonasalessi/cdd-lint/internal/git"
)

// stagedPaths lists the staged files under root as slash-separated paths
// relative to it. Git names them relative to the top level, so they are
// resolved through it; a staged file elsewhere in the repository belongs to
// another project and is dropped.
func stagedPaths(ctx context.Context, root string) ([]string, error) {
	top, err := git.Toplevel(ctx, ".")
	if err != nil {
		return nil, err
	}
	names, err := git.Staged(ctx, ".")
	if err != nil {
		return nil, err
	}
	absRoot, err := resolvedAbs(root)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, name := range names {
		if rel, ok := relativeTo(absRoot, filepath.Join(top, filepath.FromSlash(name))); ok {
			paths = append(paths, filepath.ToSlash(rel))
		}
	}
	return paths, nil
}
