package analyze

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
)

// walker descends from start, which is root or a directory under it, and
// keeps every file the filter claims, measured or not, with paths relative
// to root.
// Directories detect.SkipDir names, including version control and build
// output, are never entered unless start itself is one: the caller asked for
// it. A canceled context ends the walk with what it found so far, because Run
// turns that into a partial result rather than an error.
type walker struct {
	filter fileFilter
	root   string
	start  string
	found  []candidate
	// nestedConfigs records a configuration file below root as a warning.
	nestedConfigs bool
	nested        []string
}

// run performs the walk and returns what it kept.
func (w *walker) run(ctx context.Context) ([]candidate, error) {
	err := filepath.WalkDir(w.start, func(path string, entry fs.DirEntry, err error) error {
		return w.visit(ctx, path, entry, err)
	})
	if err != nil && !stoppedEarly(err) {
		return nil, fmt.Errorf("walk %s: %w", w.start, err)
	}
	return w.found, nil
}

// visit is the WalkDir callback: it stops on a canceled context, passes a
// walk error up, decides whether to enter a directory and keeps a file.
func (w *walker) visit(ctx context.Context, path string, entry fs.DirEntry, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	if entry.IsDir() {
		return w.enter(path, entry)
	}
	return w.keep(path)
}

// enter skips a directory the run never descends into, unless it is the
// start itself.
func (w *walker) enter(path string, entry fs.DirEntry) error {
	if path != w.start && detect.SkipDir(entry.Name()) {
		return filepath.SkipDir
	}
	return nil
}

// keep records path when the filter claims it.
func (w *walker) keep(path string) error {
	rel, err := filepath.Rel(w.root, path)
	if err != nil {
		return err
	}
	slashed := filepath.ToSlash(rel)
	w.noteNestedConfig(slashed)
	if c, claimed := w.filter.claim(slashed); claimed {
		w.found = append(w.found, c)
	}
	return nil
}

// noteNestedConfig warns about a configuration file in a subdirectory that
// exclude does not cover: one run uses one configuration.
func (w *walker) noteNestedConfig(rel string) {
	if !w.nestedConfigs || path.Base(rel) != config.NestedConfigName || path.Dir(rel) == "." {
		return
	}
	if !w.filter.excluded(rel) {
		w.nested = append(w.nested, nestedConfigWarning(rel))
	}
}

// nestedConfigWarning says that a nested configuration file has no effect.
func nestedConfigWarning(rel string) string {
	return fmt.Sprintf("%s is ignored: a run uses one configuration; "+
		"use per-path patterns in this file or --config", rel)
}
