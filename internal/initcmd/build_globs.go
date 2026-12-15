package initcmd

import (
	"slices"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// testGlobs joins the test globs of every selected language.
func testGlobs(a Answers, specs []config.LanguageSpec) []string {
	return globsOf(a, specs, func(d config.Defaults) []string { return d.Tests }).joined()
}

// excludes joins the default exclude globs of every selected language.
// Without DefaultExcludes the list stays empty.
func excludes(a Answers, specs []config.LanguageSpec) []string {
	if !a.DefaultExcludes {
		return []string{}
	}
	return globsOf(a, specs, func(d config.Defaults) []string { return d.Exclude }).joined()
}

// defaultGlobs is one default glob list of the selected languages.
type defaultGlobs struct {
	selected []config.LanguageSpec
	list     func(config.Defaults) []string
}

// globsOf is the list of the languages a selects, in specs order.
func globsOf(a Answers, specs []config.LanguageSpec, list func(config.Defaults) []string) defaultGlobs {
	var selected []config.LanguageSpec
	for _, spec := range specs {
		if slices.Contains(a.Languages, spec.ID) {
			selected = append(selected, spec)
		}
	}
	return defaultGlobs{selected: selected, list: list}
}

// joined is the union of the lists, deduplicated in specs order, with each
// glob scoped to the languages that list it.
func (g defaultGlobs) joined() []string {
	var out []string
	for _, glob := range g.union() {
		out = append(out, g.scoped(glob)...)
	}
	return cleanList(out)
}

// union joins the lists as they are, deduplicated in specs order.
func (g defaultGlobs) union() []string {
	var out []string
	for _, spec := range g.selected {
		out = append(out, g.list(spec.Defaults)...)
	}
	return cleanList(out)
}

// scoped is glob as written for the selected languages. A glob that every
// one of them lists, or that already ends in an extension of the ones that
// list it, is kept. Any other glob is written once per extension of the
// languages that list it, so it never reaches the files of the others.
func (g defaultGlobs) scoped(glob string) []string {
	holders := g.holders(glob)
	extensions := extensionsOf(holders)
	if len(holders) == len(g.selected) || endsInOneOf(glob, extensions) {
		return []string{glob}
	}
	out := make([]string, len(extensions))
	for i, ext := range extensions {
		out[i] = withExtension(glob, ext)
	}
	return out
}

// holders are the selected languages whose list holds glob.
func (g defaultGlobs) holders(glob string) []config.LanguageSpec {
	var out []config.LanguageSpec
	for _, spec := range g.selected {
		if slices.Contains(cleanList(g.list(spec.Defaults)), glob) {
			out = append(out, spec)
		}
	}
	return out
}

// extensionsOf lists the extensions of specs, in specs order.
func extensionsOf(specs []config.LanguageSpec) []string {
	var out []string
	for _, spec := range specs {
		out = append(out, spec.Extensions...)
	}
	return out
}

// endsInOneOf reports whether glob ends in one of extensions, whatever the
// case.
func endsInOneOf(glob string, extensions []string) bool {
	lower := strings.ToLower(glob)
	return slices.ContainsFunc(extensions, func(ext string) bool {
		return strings.HasSuffix(lower, strings.ToLower(ext))
	})
}

// withExtension narrows glob to the files with extension ext: a glob that
// ends in "**" matches every file below, the others match one name.
func withExtension(glob, ext string) string {
	if strings.HasSuffix(glob, "**") {
		return glob + "/*" + ext
	}
	return glob + ext
}
