package initcmd

import (
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// testGlobs joins the test globs of every selected language.
func testGlobs(a Answers, specs []config.LanguageSpec) []string {
	return unionGlobs(a, specs, func(d config.Defaults) []string { return d.Tests })
}

// excludes joins the default exclude globs of every selected language.
// Without DefaultExcludes the list stays empty.
func excludes(a Answers, specs []config.LanguageSpec) []string {
	if !a.DefaultExcludes {
		return []string{}
	}
	return unionGlobs(a, specs, func(d config.Defaults) []string { return d.Exclude })
}

// unionGlobs joins one default glob list of every selected language,
// deduplicated in specs order.
func unionGlobs(a Answers, specs []config.LanguageSpec, list func(config.Defaults) []string) []string {
	out := []string{}
	for _, spec := range specs {
		if slices.Contains(a.Languages, spec.ID) {
			out = append(out, list(spec.Defaults)...)
		}
	}
	return cleanList(out)
}
