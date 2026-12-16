package typescript

import "github.com/jonasalessi/cdd-lint/internal/analyze"

// starModules lists, once per scope, the modules a scope re-exports with
// `export *`.
type starModules struct {
	table   *analyze.Table
	modules *moduleResolver
	byScope map[string][]location
}

// of returns the distinct modules scope re-exports with `export *`, in the
// order of their first re-export.
func (s *starModules) of(scope string) []location {
	if mods, ok := s.byScope[scope]; ok {
		return mods
	}
	mods := s.collect(scope)
	s.byScope[scope] = mods
	return mods
}

// collect locates the `export *` modules of scope, each module once.
func (s *starModules) collect(scope string) []location {
	var mods []location
	seen := map[location]bool{}
	for _, d := range s.table.Lookup(scope, namespaceName) {
		spec, _ := parseReexportRef(d.Ref)
		m := s.modules.location(scope, spec)
		if !seen[m.identity()] {
			seen[m.identity()] = true
			mods = append(mods, m)
		}
	}
	return mods
}
