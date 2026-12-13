package analyze

import (
	"cmp"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Table is the project table of one language, or of the languages that
// share it: every declaration of every file the config claims, the files
// that include and exclude leave out included.
type Table struct {
	byName  map[UnitKey][]Declaration
	byScope map[string][]Declaration
	types   map[string][]Declaration
}

// newTable indexes decls by scope and by scope plus name.
func newTable(decls []Declaration) *Table {
	t := &Table{
		byName:  map[UnitKey][]Declaration{},
		byScope: map[string][]Declaration{},
		types:   map[string][]Declaration{},
	}
	for _, d := range decls {
		t.add(d)
	}
	return t
}

func (t *Table) add(d Declaration) {
	key := UnitKey{Scope: d.Scope, Name: d.Name}
	t.byName[key] = append(t.byName[key], d)
	t.byScope[d.Scope] = append(t.byScope[d.Scope], d)
	if d.Kind == DeclType {
		t.types[d.Name] = append(t.types[d.Name], d)
	}
}

// Lookup returns the declarations of name in scope.
func (t *Table) Lookup(scope, name string) []Declaration {
	if t == nil {
		return nil
	}
	return t.byName[UnitKey{Scope: scope, Name: name}]
}

// InScope returns every declaration of scope.
func (t *Table) InScope(scope string) []Declaration {
	if t == nil {
		return nil
	}
	return t.byScope[scope]
}

// typesNamed returns the type declarations of name in every scope.
func (t *Table) typesNamed(name string) []Declaration {
	return t.types[name]
}

// HasScope reports whether any declaration lives in scope.
func (t *Table) HasScope(scope string) bool {
	return len(t.InScope(scope)) > 0
}

// tableName is the project table a language reads: the one it shares with
// other languages, or its own.
func tableName(spec config.LanguageSpec) string {
	if spec.SharedTable != "" {
		return spec.SharedTable
	}
	return string(spec.ID)
}

// buildTables builds the project table each language reads from the facts
// of every collected file, in path order, with the declaration file set.
// Languages that share a table get the same one.
func buildTables(facts map[string]collected, tableNames map[config.Language]string) map[config.Language]*Table {
	byTable := map[string]*Table{}
	for name, decls := range declarationsByTable(facts, tableNames) {
		byTable[name] = newTable(decls)
	}
	out := make(map[config.Language]*Table, len(tableNames))
	for lang, name := range tableNames {
		out[lang] = byTable[name]
	}
	return out
}

// declarationsByTable gathers the declarations of every collected file
// under the table its language reads.
func declarationsByTable(facts map[string]collected, tableNames map[config.Language]string) map[string][]Declaration {
	out := map[string][]Declaration{}
	for _, c := range sortedCollected(facts) {
		name := tableNames[c.lang]
		for _, d := range c.facts.Declarations {
			d.File = c.path
			out[name] = append(out[name], d)
		}
	}
	return out
}

// sortedCollected returns the collected files in path order.
func sortedCollected(facts map[string]collected) []collected {
	out := make([]collected, 0, len(facts))
	for _, c := range facts {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b collected) int { return cmp.Compare(a.path, b.path) })
	return out
}
