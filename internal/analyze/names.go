package analyze

import "github.com/jonasalessi/cdd-lint/internal/config"

// qualifyNames prefixes a type unit's name with its scope when the project
// table of its language declares a type of that name in another scope too,
// so two units never share a name in the report. The table holds the whole
// project, so a narrowed run names a unit the way a full run does.
func qualifyNames(units []*assembledUnit, tables map[config.Language]*Table) {
	for _, u := range units {
		if ambiguous(u, tables[u.lang]) {
			u.unit.Name = u.unit.Key.Scope + "." + u.unit.Name
		}
	}
}

// ambiguous reports whether u is a type unit whose name is declared as a
// type in more than one scope.
func ambiguous(u *assembledUnit, t *Table) bool {
	key := u.unit.Key
	if key.Scope == "" || key.Name != u.unit.Name || t == nil {
		return false
	}
	scopes := map[string]bool{}
	for _, d := range t.typesNamed(key.Name) {
		scopes[d.Scope] = true
	}
	return len(scopes) > 1
}
