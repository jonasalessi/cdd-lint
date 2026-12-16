package jvm

import (
	"context"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// fileScope resolves simple and qualified names the way the compiler does
// for one file: single-type imports, then the same package, then on-demand
// imports, then the default imports of the language. Once ctx ends it
// resolves nothing more.
type fileScope struct {
	ctx      context.Context
	table    *analyze.Table
	pkg      string
	imports  importIndex
	platform Platform
}

// newFileScope returns the scope of f, with its type imports indexed.
func newFileScope(ctx context.Context, f *File, table *analyze.Table, p Platform) *fileScope {
	return &fileScope{
		ctx: ctx, table: table, pkg: f.Package, platform: p,
		imports: indexImports(ctx, f.Imports, table),
	}
}

// stopped reports whether the run ended, so the scope looks nothing more up.
func (s *fileScope) stopped() bool {
	return s.ctx.Err() != nil
}

// simple resolves one simple name.
func (s *fileScope) simple(name string, form Form) target {
	if path, ok := s.imports.single[name]; ok {
		return s.imported(path, form)
	}
	if t := declared(s.table.Lookup(s.pkg, name)); t.found() {
		return t
	}
	if t := s.fromOnDemand(name); t.found() {
		return t
	}
	return s.fromDefaults(name)
}

// imported resolves the path a single-type import binds. A project path the
// table does not hold is a doubt at the import, never a guess here, and a
// callee may be an external function rather than a type.
func (s *fileScope) imported(path string, form Form) target {
	if t := lookupPath(s.table, path); t.found() {
		return t
	}
	if form == FormCall || s.isProjectPath(path) {
		return target{}
	}
	return external(path, s.platform)
}

// fromOnDemand resolves name among what the on-demand imports bring in:
// the types of a package, or the nested types of a project type.
func (s *fileScope) fromOnDemand(name string) target {
	for _, path := range s.imports.onDemand {
		if t := declared(s.table.Lookup(path, name)); t.found() {
			return t
		}
		if t := lookupPath(s.table, qualify(path, name)); t.isNested() {
			return t
		}
	}
	return target{}
}

// fromDefaults resolves name among the types the default imports bring in.
func (s *fileScope) fromDefaults(name string) target {
	pkg, ok := s.platform.Defaults[name]
	if !ok {
		return target{}
	}
	return target{kind: targetStdlib, key: qualify(pkg, name)}
}

// qualified resolves a name written with its package, e.g. an inline
// `com.acme.Money`. Outside the project only a standard-library path is
// classified: any other dotted name may be a nested type of an unresolved
// one.
func (s *fileScope) qualified(ref Ref) target {
	if len(ref.Segments) < 2 {
		return target{}
	}
	path := strings.Join(ref.Segments, ".")
	if t := lookupPath(s.table, path); t.found() {
		return t
	}
	if ref.Form == FormType && s.platform.IsStdlib != nil && s.platform.IsStdlib(path) {
		return target{kind: targetStdlib, key: path}
	}
	return target{}
}

// isProjectPath reports whether a qualified path is the project's by its
// prefix or by its package being in the table.
func (s *fileScope) isProjectPath(path string) bool {
	return IsInternal(path, s.platform.Prefixes) || s.table.HasScope(parent(path))
}

// parent returns path without its last segment.
func parent(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[:i]
	}
	return ""
}

// unitScope adds the names one unit binds to the file scope.
type unitScope struct {
	*fileScope
	local, classes, bound Names
}

// resolve returns what ref names inside the unit. A variable of the same
// name shadows a type in an expression, and the unit's own names resolve to
// itself. A project type keeps what the rest of the name reaches inside it.
// Once the run ended, ref resolves to nothing.
func (u *unitScope) resolve(ref Ref) target {
	if u.stopped() {
		return target{}
	}
	first := ref.Segments[0]
	if ref.Form != FormType && u.bound.Has(first) {
		return target{}
	}
	if u.local.Has(first) {
		return target{kind: targetSelf}
	}
	if t := u.simple(first, ref.Form); t.found() {
		return t.below(u.table, ref.Segments[1:])
	}
	return u.qualified(ref)
}
