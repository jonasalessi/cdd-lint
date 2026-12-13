package analyze

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// candidate is one file the walk selected: its slash-separated path
// relative to the run root, and the language whose extension claims it.
type candidate struct {
	path string
	lang config.Language
	// measured is false for a file that exclude matches or include leaves
	// out: it is part of the project, so its declarations feed the project
	// table, but it is never in scope.
	measured bool
}

// found is what the collection step selected: every file of the project
// the configuration claims, and the ones in scope of the run.
type found struct {
	// all is every claimed file, measured or not, in path order.
	all []candidate
	// scope holds the paths of the files the report is about.
	scope map[string]bool
	// narrowed is true when the run was given paths.
	narrowed bool
	// nested are the warnings about nested configuration files.
	nested []string
}

// selected returns the languages of the files in scope.
func (f found) selected() map[config.Language]bool {
	out := map[config.Language]bool{}
	for _, c := range f.all {
		if f.scope[c.path] {
			out[c.lang] = true
		}
	}
	return out
}

// finder selects the files of a run: the whole tree for the project table,
// and the paths the caller named for the scope.
type finder struct {
	filter fileFilter
	// skipUnclaimed drops a named file the filter rejects instead of failing.
	skipUnclaimed bool
}

// find walks the whole tree under root for the project table. A non-empty
// paths narrows the scope to the named files and directories; a file named
// twice, directly or through its directory, is in scope once.
func (fd finder) find(ctx context.Context, root string, paths []string) (found, error) {
	w := &walker{filter: fd.filter, root: root, start: root, nestedConfigs: true}
	all, err := w.run(ctx)
	if err != nil {
		return found{}, err
	}
	f := found{all: all, scope: pathSet(measured(all)), narrowed: len(paths) > 0, nested: w.nested}
	if !f.narrowed {
		return f, nil
	}
	named, err := fd.findNamed(ctx, root, paths)
	if err != nil {
		return found{}, err
	}
	f.scope = pathSet(named)
	f.all = mergeCandidates(all, named)
	return f, nil
}

// findNamed resolves every requested path.
func (fd finder) findNamed(ctx context.Context, root string, paths []string) ([]candidate, error) {
	var named []candidate
	for _, rel := range paths {
		if ctx.Err() != nil {
			break
		}
		more, err := fd.findPath(ctx, root, rel)
		if err != nil {
			return nil, err
		}
		named = append(named, more...)
	}
	return named, nil
}

// findPath resolves one requested path: a directory is walked, a file is
// checked on its own. The caller asked for the file by name, so one the run
// would silently pass over in a walk is an error here, unless the finder
// skips unclaimed files.
func (fd finder) findPath(ctx context.Context, root, rel string) ([]candidate, error) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	link, err := os.Lstat(full)
	if err != nil {
		return nil, namedPathError(rel, err)
	}
	info, err := os.Stat(full)
	if err != nil {
		return nil, namedPathError(rel, err)
	}
	if link.Mode()&os.ModeSymlink != 0 && info.IsDir() {
		return fd.symlinkedDirectory(rel)
	}
	if info.IsDir() {
		return fd.walk(ctx, root, full)
	}
	c, err := fd.filter.file(rel)
	if err != nil {
		if fd.skipUnclaimed && errors.Is(err, errIneligible) {
			return nil, nil
		}
		return nil, err
	}
	return []candidate{c}, nil
}

// symlinkedDirectory is never walked. A caller that named it by hand is
// told so; one that passes on whatever git staged has it dropped, the way
// a walk drops it.
func (fd finder) symlinkedDirectory(rel string) ([]candidate, error) {
	if fd.skipUnclaimed {
		return nil, nil
	}
	return nil, fmt.Errorf("%s: symlinked directory is not supported", rel)
}

// walk descends from start and returns every file the run measures.
func (fd finder) walk(ctx context.Context, root, start string) ([]candidate, error) {
	all, err := (&walker{filter: fd.filter, root: root, start: start}).run(ctx)
	return measured(all), err
}

// measured keeps the candidates the run measures.
func measured(candidates []candidate) []candidate {
	var out []candidate
	for _, c := range candidates {
		if c.measured {
			out = append(out, c)
		}
	}
	return out
}

// pathSet returns the paths of candidates as a set.
func pathSet(candidates []candidate) map[string]bool {
	out := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		out[c.path] = true
	}
	return out
}

// mergeCandidates adds the named files a walk does not enter, such as a
// file under a skipped directory, and keeps path order.
func mergeCandidates(all, named []candidate) []candidate {
	seen := pathSet(all)
	out := slices.Clone(all)
	for _, c := range named {
		if !seen[c.path] {
			seen[c.path] = true
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b candidate) int { return strings.Compare(a.path, b.path) })
	return out
}

// namedPathError reports a failed lookup by the path the caller named, the
// way the other path errors do, instead of by the system call that failed.
func namedPathError(rel string, err error) error {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return fmt.Errorf("%s: %w", rel, pathErr.Err)
	}
	return err
}
