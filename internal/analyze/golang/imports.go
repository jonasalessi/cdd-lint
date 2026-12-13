package golang

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// The two import names that bind no qualifier: a dot import drops the
// exported names of a package into the file scope, and a blank import is a
// side effect.
const (
	dotImport   = "."
	blankImport = "_"
)

// importSet is what the imports of one file bind: a qualifier per import
// path, and the paths a dot import opens.
type importSet struct {
	byName map[string]string
	dots   []string
	specs  []*ast.ImportSpec
}

// importsOf reads the imports of file, with the package names of the
// project from table. A path that strconv cannot unquote binds nothing.
func importsOf(file *ast.File, table *analyze.Table) *importSet {
	s := &importSet{byName: map[string]string{}, specs: file.Imports}
	for _, spec := range file.Imports {
		s.add(spec, table)
	}
	return s
}

// add records the name one spec binds.
func (s *importSet) add(spec *ast.ImportSpec, table *analyze.Table) {
	importPath, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return
	}
	switch name := bindingOf(spec, importPath, table); name {
	case dotImport:
		s.dots = append(s.dots, importPath)
	case blankImport:
	default:
		s.byName[name] = importPath
	}
}

// pathOf returns the import path a qualifier names.
func (s *importSet) pathOf(name string) (string, bool) {
	p, ok := s.byName[name]
	return p, ok
}

// bindingOf returns the alias of a spec. Without one, an import of a project
// package binds the name of its package clause, and any other import the
// name goimports assumes for the path.
func bindingOf(spec *ast.ImportSpec, importPath string, table *analyze.Table) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	if name := packageName(table, importPath); name != "" {
		return name
	}
	return assumedName(importPath)
}

// internalPaths tells the import paths of the project from the others: the
// module of the file and the configured prefixes.
type internalPaths struct {
	module   string
	prefixes []string
}

// contains reports whether importPath equals one of the internal roots or is
// a slash-delimited subpath of one.
func (p internalPaths) contains(importPath string) bool {
	for _, root := range append([]string{p.module}, p.prefixes...) {
		if root != "" && (importPath == root || strings.HasPrefix(importPath, root+"/")) {
			return true
		}
	}
	return false
}
