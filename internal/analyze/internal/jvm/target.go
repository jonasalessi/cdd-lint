package jvm

import (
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

// target is a resolved name: its kind and, for a type, its fully qualified
// name.
type target struct {
	kind targetKind
	key  string
}

// found reports whether the name resolved to anything.
func (t target) found() bool {
	return t.kind != targetNone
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
			return target{kind: targetProjectType, key: qualify(d.Scope, d.Name)}
		}
	}
	if len(decls) == 0 {
		return target{}
	}
	return target{kind: targetProjectFunction, key: qualify(decls[0].Scope, decls[0].Name)}
}

// lookupPath resolves a qualified path against the table, longest package
// first, so the nested type of `com.acme.Outer.Inner` resolves to the
// top-level type com.acme.Outer.
func lookupPath(table *analyze.Table, path string) target {
	segments := strings.Split(path, ".")
	for i := len(segments) - 1; i >= 1; i-- {
		scope := strings.Join(segments[:i], ".")
		if t := declared(table.Lookup(scope, segments[i])); t.found() {
			return t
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
