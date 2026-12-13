package config

// testRules checks the settings that need the tests globs: V14.
type testRules struct{ v *validator }

// check runs the group's rules on cfg. Without tests no file is a test, so
// a test limit or a side-only item would be a guess.
func (r testRules) check(cfg *Config) {
	if len(cfg.Tests) > 0 {
		return
	}
	for _, lang := range sortedLanguages(cfg.TestICPLimits, r.v.specs) {
		r.v.errorf(RuleTests, "test-icp-limits.%s: needs the tests globs", lang)
	}
	for _, lang := range sortedLanguages(cfg.Items, r.v.specs) {
		r.sidedItems(lang, cfg.Items[lang])
	}
}

func (r testRules) sidedItems(lang Language, patterns PatternItems) {
	for _, p := range patterns {
		for _, id := range sortedItems(p.Items) {
			if side := p.Items[id].AppliesTo; side != SideBoth && IsSide(side) {
				r.v.errorf(RuleTests, "items.%s.%q.%s: applies_to %s needs the tests globs", lang, p.Pattern, id, side)
			}
		}
	}
}
