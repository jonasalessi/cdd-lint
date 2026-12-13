package analyze

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// configuredLanguages are the registry languages the configuration names,
// whether or not their analyzer is available, with the language each
// extension claims and the project table each language reads.
type configuredLanguages struct {
	list       []Language
	byExt      map[string]config.Language
	tableNames map[config.Language]string
}

// indexConfigured records every configured language known to the registry,
// regardless of whether its analyzer is available.
func indexConfigured(req Request) (configuredLanguages, error) {
	c := configuredLanguages{byExt: map[string]config.Language{}, tableNames: map[config.Language]string{}}
	known := make(map[config.Language]bool, len(req.Languages))
	for _, lang := range req.Languages {
		known[lang.Spec.ID] = true
		if _, configured := req.Config.Items[lang.Spec.ID]; configured {
			c.add(lang)
		}
	}
	return c, checkUnknown(req.Config, known)
}

// add records lang with the extensions it claims and the table it reads.
func (c *configuredLanguages) add(lang Language) {
	c.list = append(c.list, lang)
	c.tableNames[lang.Spec.ID] = tableName(lang.Spec)
	for _, ext := range lang.Spec.Extensions {
		c.byExt[strings.ToLower(ext)] = lang.Spec.ID
	}
}

// selected returns the languages of the files in scope, plus every
// configured language that shares a project table with one of them, so a
// narrowed run sees the declarations a full run sees.
func (c *configuredLanguages) selected(f found) map[config.Language]bool {
	shared := map[string]bool{}
	for lang := range f.selected() {
		shared[c.tableNames[lang]] = true
	}
	out := map[config.Language]bool{}
	for lang, table := range c.tableNames {
		if shared[table] {
			out[lang] = true
		}
	}
	return out
}

// checkUnknown reports a language the configuration names and the registry
// does not know; config.Validate rejects the same file earlier.
func checkUnknown(cfg *config.Config, known map[config.Language]bool) error {
	var unknown []string
	for id := range cfg.Items {
		if !known[id] {
			unknown = append(unknown, string(id))
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	return fmt.Errorf("unknown language %s in items", strings.Join(unknown, ", "))
}
