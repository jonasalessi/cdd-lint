package analyze

import (
	"cmp"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// keySet is a set of unit keys per language.
type keySet map[config.Language]map[UnitKey]bool

func (s keySet) add(lang config.Language, keys []UnitKey) {
	if s[lang] == nil {
		s[lang] = map[UnitKey]bool{}
	}
	for _, k := range keys {
		s[lang][k] = true
	}
}

func (s keySet) any(lang config.Language, keys []UnitKey) bool {
	for _, k := range keys {
		if s[lang][k] {
			return true
		}
	}
	return false
}

// secondRound returns the measured files out of scope that a narrowed run
// must collect fully so the units in scope are counted whole: a file that holds
// a member of a unit in scope, and a file that declares a type a unit in
// scope is keyed by, such as the owner of a member in scope or a twin of a
// type in scope.
func secondRound(facts map[string]collected, scope map[string]bool) []collectJob {
	keys := scopeKeys(facts, scope)
	var jobs []collectJob
	for _, c := range facts {
		if scope[c.path] || c.full || !c.measured {
			continue
		}
		if keys.any(c.lang, c.facts.MemberOwners) || keys.any(c.lang, typeKeys(c.facts)) {
			jobs = append(jobs, collectJob{candidate: c.candidate, full: true})
		}
	}
	slices.SortFunc(jobs, func(a, b collectJob) int { return cmp.Compare(a.path, b.path) })
	return jobs
}

// scopeKeys returns the keys of the units with code in scope: the types
// declared in scope and the owners of the members in scope.
func scopeKeys(facts map[string]collected, scope map[string]bool) keySet {
	keys := keySet{}
	for _, c := range facts {
		if scope[c.path] {
			keys.add(c.lang, typeKeys(c.facts))
			keys.add(c.lang, c.facts.MemberOwners)
		}
	}
	return keys
}

// typeKeys returns the keys of the types a file declares.
func typeKeys(f Facts) []UnitKey {
	var out []UnitKey
	for _, d := range f.Declarations {
		if d.Kind == DeclType {
			out = append(out, UnitKey{Scope: d.Scope, Name: d.Name})
		}
	}
	return out
}
