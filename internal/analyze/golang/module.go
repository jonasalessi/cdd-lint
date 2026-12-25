package golang

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// externalTestSuffix ends the name of an external test package, which is a
// package of its own beside the one it tests.
const externalTestSuffix = "_test"

// goModFile is the module manifest a package path starts from.
const goModFile = "go.mod"

// moduleIndex finds the module of a directory: the nearest go.mod at or
// above it, up to the project root. It caches what it read, and a mutex keeps
// the cache safe when several analyzers share the index.
type moduleIndex struct {
	root  string
	mu    sync.Mutex
	byDir map[string]moduleRoot
}

// moduleRoot is the module of one directory. A directory with no go.mod at
// or above it has none.
type moduleRoot struct {
	dir   string
	path  string
	found bool
}

// newModuleIndex returns an empty index of the project at root.
func newModuleIndex(root string) *moduleIndex {
	return &moduleIndex{root: root, byDir: map[string]moduleRoot{}}
}

// scope returns the import path of the package of the file at filePath, a
// slash path relative to the root. An external test package gets its own
// scope, because it is a package of its own.
func (m *moduleIndex) scope(filePath, pkgName string) string {
	scope := m.importPath(path.Dir(filePath))
	if strings.HasSuffix(pkgName, externalTestSuffix) {
		return scope + externalTestSuffix
	}
	return scope
}

// modulePath returns the module path of the file at filePath, or "" when no
// go.mod holds it.
func (m *moduleIndex) modulePath(filePath string) string {
	return m.nearest(path.Dir(filePath)).path
}

// importPath joins the module path with the directory below the module root.
// Without a module the directory itself is the scope.
func (m *moduleIndex) importPath(dir string) string {
	mod := m.nearest(dir)
	if !mod.found {
		return dir
	}
	if mod.dir == dir {
		return mod.path
	}
	return mod.path + "/" + strings.TrimPrefix(dir, mod.dir+"/")
}

// nearest returns the module of dir, reading each go.mod once.
func (m *moduleIndex) nearest(dir string) moduleRoot {
	m.mu.Lock()
	mod, ok := m.byDir[dir]
	m.mu.Unlock()
	if ok {
		return mod
	}
	mod = m.find(dir)
	m.mu.Lock()
	m.byDir[dir] = mod
	m.mu.Unlock()
	return mod
}

// find looks for go.mod in dir and then in its parents.
func (m *moduleIndex) find(dir string) moduleRoot {
	modPath, err := readModulePath(filepath.Join(m.root, filepath.FromSlash(dir)))
	if err == nil && modPath != "" {
		return moduleRoot{dir: dir, path: modPath, found: true}
	}
	if dir == "." || dir == "/" || dir == "" {
		return moduleRoot{}
	}
	return m.nearest(path.Dir(dir))
}

// readModulePath reads the module line of the go.mod in dir. A missing,
// non-regular or oversized file, or a file without a module line, yields "".
func readModulePath(dir string) (string, error) {
	data, err := regularfile.Read(filepath.Join(dir, goModFile))
	if errors.Is(err, fs.ErrNotExist) ||
		errors.Is(err, regularfile.ErrNotRegular) ||
		errors.Is(err, regularfile.ErrTooLarge) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return scanModuleLine(bufio.NewScanner(bytes.NewReader(data)))
}

// scanModuleLine returns the path of the first `module` line.
func scanModuleLine(sc *bufio.Scanner) (string, error) {
	for sc.Scan() {
		if mod, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(mod), `"`), nil
		}
	}
	return "", sc.Err()
}
