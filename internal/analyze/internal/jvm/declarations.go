package jvm

import (
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// DeclNested is the kind of a nested type in the project table. Its Name is
// the path from the top-level type down, `Outer.Inner`, so a simple name
// never finds it and the top-level type stays the unit it couples to.
const DeclNested analyze.DeclKind = "nested_type"

// KindClass is the declared kind of a class, the only kind a class can
// extend. A type's declared kind is the Ref of its table entry.
const KindClass = "class"

// TypeDecl returns the table entry of a top-level type of the given kind.
func TypeDecl(pkg, name, kind string) analyze.Declaration {
	return analyze.Declaration{Scope: pkg, Name: name, Kind: analyze.DeclType, Ref: kind}
}

// NestedDecl returns the table entry of a nested type, named by its path
// from the top-level type down.
func NestedDecl(pkg string, path []string, kind string) analyze.Declaration {
	return analyze.Declaration{Scope: pkg, Name: strings.Join(path, "."), Kind: DeclNested, Ref: kind}
}
