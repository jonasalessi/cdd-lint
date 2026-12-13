package report

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// outputFileMode is the permission of a report written to a file. A report
// is meant to be read by humans and by CI, never kept secret.
const outputFileMode = 0o644

// outputPath resolves the configured file against root. The configuration
// may come from a repository the user did not write, so the report never
// lands outside the project: an absolute path or a way out through ".." is
// refused before anything is touched.
func outputPath(root, configured string) (string, error) {
	if filepath.IsAbs(configured) {
		return "", fmt.Errorf("outputFile %s: must be relative to the configuration, inside the project", configured)
	}
	path := filepath.Join(root, configured)
	if !within(root, path) {
		return "", fmt.Errorf("outputFile %s: leaves the project directory", configured)
	}
	return path, nil
}

// within reports whether path is root or lies under it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// writeFile creates or truncates path. The report is rendered before the
// file is touched, so a format error never leaves an empty file behind. A
// symlink in the parent directory or as the target itself could lead out of
// root, so both are refused.
func writeFile(root, path string, data []byte) error {
	if err := checkOutputDir(root, filepath.Dir(path)); err != nil {
		return err
	}
	if err := checkOutputTarget(path); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, outputFileMode); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// checkOutputDir requires dir to exist, be a directory and still lie under
// root once every symlink on both sides is resolved.
func checkOutputDir(root, dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("output directory %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output directory %s: not a directory", dir)
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("output directory %s: %w", dir, err)
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("output directory %s: %w", dir, err)
	}
	if !within(realRoot, realDir) {
		return fmt.Errorf("output directory %s: a symlink leaves the project directory", dir)
	}
	return nil
}

// checkOutputTarget refuses an existing target that is a symlink; a missing
// or regular file is fine.
func checkOutputTarget(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("output file %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("output file %s: is a symlink", path)
	}
	return nil
}
