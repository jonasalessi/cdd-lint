package jvm

import (
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// targetKind is what a resolved name turned out to be.
type targetKind uint8

const (
	targetNone targetKind = iota
	targetSelf
	targetProjectType
	targetProjectFunction
	targetStdlib
	targetFramework
)

// target is a resolved name: its kind and, for a type, the fully qualified
// name of its top-level type. A project type also keeps the table entry of
// the type the name reaches, nested or not.
type target struct {
	kind targetKind
	key  string
	decl analyze.Declaration
	// member is set when the name goes on past a project type to something
	// the table does not record as one of its nested types: a member, such
	// as the `rate` of `Rates.rate`.
	member bool
}

// found reports whether the name resolved to anything.
func (t target) found() bool {
	return t.kind != targetNone
}

// isType reports whether the name reaches a project type, nested or not.
func (t target) isType() bool {
	return t.kind == targetProjectType && !t.member
}

// isClass reports whether the name reaches a project class.
func (t target) isClass() bool {
	return t.isType() && t.decl.Ref == KindClass
}

// isNested reports whether the name reaches a nested project type.
func (t target) isNested() bool {
	return t.isType() && t.decl.Kind == DeclNested
}

// below returns the target of what inner names inside the project type t:
// t itself when inner is empty, a nested type the table records, or else a
// member of t.
func (t target) below(table *analyze.Table, inner []string) target {
	if !t.isType() || len(inner) == 0 {
		return t
	}
	path := t.decl.Name + "." + strings.Join(inner, ".")
	for _, d := range table.Lookup(t.decl.Scope, path) {
		if d.Kind == DeclNested {
			t.decl = d
			return t
		}
	}
	t.member = true
	return t
}

// qualify joins a scope and a name the way the language writes them.
func qualify(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}

// declared returns the target of decls, a type before a function, so a
// Kotlin factory function named after its class leaves the class a type.
func declared(decls []analyze.Declaration) target {
	for _, d := range decls {
		if d.Kind == analyze.DeclType {
			return target{kind: targetProjectType, key: qualify(d.Scope, d.Name), decl: d}
		}
	}
	if len(decls) == 0 {
		return target{}
	}
	return target{kind: targetProjectFunction, key: qualify(decls[0].Scope, decls[0].Name), decl: decls[0]}
}

// maxPathSegments is the most segments a path resolves with. Packages and
// nesting stay far below it, and it keeps the lookups of a path, one per
// segment, linear in the path's length.
const maxPathSegments = 64

// lookupPath resolves a qualified path against the table, longest package
// first, so `com.acme.Outer.Inner` resolves to the top-level type
// com.acme.Outer and reaches its nested type Inner. The root package comes
// last, so a Kotlin `import Tool` reaches a Tool declared without a package.
// A path of more than maxPathSegments segments resolves to nothing.
func lookupPath(table *analyze.Table, path string) target {
	if strings.Count(path, ".") >= maxPathSegments {
		return target{}
	}
	segments := strings.Split(path, ".")
	for i, segment := range slices.Backward(segments) {
		scope := strings.Join(segments[:i], ".")
		if t := declared(table.Lookup(scope, segment)); t.found() {
			return t.below(table, segments[i+1:])
		}
	}
	return target{}
}

// external returns the target of a type that is not the project's.
func external(path string, p Platform) target {
	if p.IsStdlib != nil && p.IsStdlib(path) {
		return target{kind: targetStdlib, key: path}
	}
	return target{kind: targetFramework, key: path}
}
