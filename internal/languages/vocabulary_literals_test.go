package languages

import (
	"path"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// forbiddenLiterals is every id of the vocabulary: spelled out anywhere but
// vocabulary.go and the language spec files, it is a second copy of the
// vocabulary that will drift.
func forbiddenLiterals() map[string]bool {
	out := map[string]bool{}
	for _, l := range All() {
		out[string(l.Spec.ID)] = true
	}
	for _, id := range config.Items() {
		out[string(id)] = true
	}
	for _, s := range config.ProjectTypes() {
		out[s] = true
	}
	for _, s := range config.LegacyModes() {
		out[s] = true
	}
	for _, s := range config.ReporterFormats() {
		out[s] = true
	}
	return out
}

// literalExempt reports whether rel may spell out vocabulary ids: the
// vocabulary itself, each language's spec, each language's standard
// library table and each tree-sitter analyzer's node-kind table. The last
// two are language knowledge like the spec, and they name modules and
// grammar nodes, such as the Node.js "console" or the TypeScript
// "switch_case", that collide with the vocabulary.
func literalExempt(rel string) bool {
	if rel == "internal/config/vocabulary.go" {
		return true
	}
	for _, pattern := range []string{"internal/analyze/*/spec.go", "internal/analyze/*/stdlib.go", "internal/analyze/*/parser.go"} {
		if ok, _ := path.Match(pattern, rel); ok {
			return true
		}
	}
	return false
}
