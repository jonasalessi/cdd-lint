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

// secondRound returns the files out of scope that a narrowed run must
// collect fully so the units in scope are counted whole: a file that holds
// a member of a unit in scope, and a file that declares the owner of a
// member in scope.
func secondRound(facts map[string]collected, scope map[string]bool) []collectJob {
	units, owners := scopeKeys(facts, scope)
	var jobs []collectJob
	for _, c := range facts {
		if scope[c.path] || c.full {
			continue
		}
		if units.any(c.lang, c.facts.MemberOwners) || owners.any(c.lang, typeKeys(c.facts)) {
			jobs = append(jobs, collectJob{candidate: c.candidate, full: true})
		}
	}
	slices.SortFunc(jobs, func(a, b collectJob) int { return cmp.Compare(a.path, b.path) })
	return jobs
}

// scopeKeys returns the keys of the units with code in scope, and the
// owners of the members in scope.
func scopeKeys(facts map[string]collected, scope map[string]bool) (units, owners keySet) {
	units, owners = keySet{}, keySet{}
	for _, c := range facts {
		if !scope[c.path] {
			continue
		}
		units.add(c.lang, typeKeys(c.facts))
		units.add(c.lang, c.facts.MemberOwners)
		owners.add(c.lang, c.facts.MemberOwners)
	}
	return units, owners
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
