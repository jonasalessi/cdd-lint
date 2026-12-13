package golang

import (
	"go/ast"
	"strconv"
	"strings"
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

// importsOf reads the imports of file. A path that strconv cannot unquote
// binds nothing.
func importsOf(file *ast.File) *importSet {
	s := &importSet{byName: map[string]string{}, specs: file.Imports}
	for _, spec := range file.Imports {
		s.add(spec)
	}
	return s
}

// add records the name one spec binds.
func (s *importSet) add(spec *ast.ImportSpec) {
	importPath, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return
	}
	switch name := bindingOf(spec, importPath); name {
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

// bindingOf returns the alias of a spec, or the name the compiler assumes.
func bindingOf(spec *ast.ImportSpec, importPath string) string {
	if spec.Name != nil {
		return spec.Name.Name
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
