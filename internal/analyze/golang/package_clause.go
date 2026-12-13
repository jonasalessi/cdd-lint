package golang

import (
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// packageClauseName names the table entry that holds the package clause of
// a file. It is a keyword, so no identifier spells it.
const packageClauseName = "package"

// declPackage is the table kind of a package clause, whose Ref holds the
// package name.
const declPackage analyze.DeclKind = "package"

// packageClause returns the table entry of the package clause of src, which
// tells an importer the name the package binds. An external test package
// and a file built only with the ignore tag do not decide that name.
func packageClause(src *source) []analyze.Declaration {
	name := src.file.Name.Name
	if src.buildIgnored || strings.HasSuffix(name, externalTestSuffix) {
		return nil
	}
	return []analyze.Declaration{{Scope: src.scope, Name: packageClauseName, Kind: declPackage, Ref: name}}
}

// packageName returns the name the project package at importPath gives its
// importers, or "" when the table holds no package clause for it.
func packageName(t *analyze.Table, importPath string) string {
	for _, d := range t.Lookup(importPath, packageClauseName) {
		if d.Kind == declPackage {
			return d.Ref
		}
	}
	return ""
}
