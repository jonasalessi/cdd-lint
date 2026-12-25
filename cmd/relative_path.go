package cmd

import (
	"path/filepath"
	"strings"
)

// resolvedAbs makes path absolute and follows the symlinks of its longest
// existing prefix, so it compares with the paths git prints, which are
// symlink-free, even when the path itself does not exist yet.
func resolvedAbs(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return resolveExistingPrefix(abs), nil
}

// resolveExistingPrefix follows symlinks in the longest existing prefix of an
// absolute path so nonexistent descendants stay un-evaluated.
func resolveExistingPrefix(abs string) string {
	return resolvePrefix(abs, filepath.EvalSymlinks)
}

func resolvePrefix(abs string, eval func(string) (string, error)) string {
	var rest []string
	for dir := abs; ; dir = filepath.Dir(dir) {
		if resolved, err := eval(dir); err == nil {
			return filepath.Join(append([]string{resolved}, rest...)...)
		}
		if filepath.Dir(dir) == dir {
			return abs
		}
		rest = append([]string{filepath.Base(dir)}, rest...)
	}
}

// relativeTo returns target relative to dir, and false when target is not
// under dir.
func relativeTo(dir, target string) (string, bool) {
	rel, err := filepath.Rel(dir, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}
