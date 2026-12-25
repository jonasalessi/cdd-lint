package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jonasalessi/cdd-lint/internal/githook"
)

// resolveHookPath resolves symlinks in the hooks directory while leaving the
// pre-commit filename itself untouched so githook's Lstat check catches a
// symlinked hook. A repository-local hooks directory whose symlink escapes the
// repository is refused.
func resolveHookPath(top, dir string) (string, error) {
	resolvedDir := resolveExistingPrefix(dir)
	if hooksDirEscapesRepo(top, dir, resolvedDir) {
		return "", untouched(fmt.Errorf("%s %w", dir, githook.ErrSymlink))
	}
	return filepath.Join(resolvedDir, preCommitHook), nil
}

func hooksDirEscapesRepo(top, rawDir, resolvedDir string) bool {
	logicalDir := rawDir
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, rawDir); err == nil {
			logicalDir = filepath.Join(resolveExistingPrefix(cwd), rel)
		}
	}
	_, insideBefore := relativeTo(top, logicalDir)
	_, insideAfter := relativeTo(top, resolvedDir)
	return insideBefore && !insideAfter
}
