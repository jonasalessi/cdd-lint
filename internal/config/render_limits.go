package config

// languageLimits is the limits section of one language.
type languageLimits struct {
	Language Language
	Patterns []patternLimitView
	Examples []string
}

// patternLimitView is one pattern with its quoted glob and its limit.
type patternLimitView struct {
	Pattern string
	Limit   int
}

// limitsView lays out the limits per language; with examples, the first
// language also carries its commented layer examples (docs/cdd.md sections
// 4B and 5.1).
func limitsView(m map[Language]PatternLimits, specs []LanguageSpec, examples bool) []languageLimits {
	var out []languageLimits
	for _, spec := range specs {
		patterns, ok := m[spec.ID]
		if !ok {
			continue
		}
		ll := languageLimits{Language: spec.ID}
		for _, p := range patterns {
			ll.Patterns = append(ll.Patterns, patternLimitView{Pattern: quote(p.Pattern), Limit: p.Limit})
		}
		if examples && len(out) == 0 {
			ll.Examples = spec.LimitExamples
		}
		out = append(out, ll)
	}
	return out
}
