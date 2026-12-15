package config

// languageRules checks that every configured language is known, that the
// language sections name the same languages and that each unit mode is
// known: V3, V11 and V13.
type languageRules struct{ v *validator }

// check runs the group's rules on cfg.
func (r languageRules) check(cfg *Config) {
	if len(cfg.Items) == 0 {
		r.v.errorf(RuleLanguages, "items: at least one language is required")
	}
	r.known("items", keys(cfg.Items))
	r.known("units", keys(cfg.Units))
	r.known("icp-limits", keys(cfg.ICPLimits))
	r.known("test-icp-limits", keys(cfg.TestICPLimits))
	r.sameLanguages(cfg)
	r.units(cfg)
}

// known reports every language of a section that no spec knows.
func (r languageRules) known(section string, langs map[Language]bool) {
	for _, lang := range sortedLanguages(langs, r.v.specs) {
		if !r.v.isLanguage(lang) {
			r.v.errorf(RuleLanguages, "%s: %q is not one of %s", section, lang, join(LanguageIDs(r.v.specs)))
		}
	}
}

// sameLanguages requires units and icp-limits for every language of items,
// and items for every language of units, icp-limits and test-icp-limits.
func (r languageRules) sameLanguages(cfg *Config) {
	items := keys(cfg.Items)
	r.required("units", keys(cfg.Units), items)
	r.required("icp-limits", keys(cfg.ICPLimits), items)
	for _, other := range []map[Language]bool{keys(cfg.Units), keys(cfg.ICPLimits), keys(cfg.TestICPLimits)} {
		r.required("items", items, other)
	}
}

// required reports every language of want that section lacks.
func (r languageRules) required(section string, have, want map[Language]bool) {
	for _, lang := range sortedLanguages(want, r.v.specs) {
		if !have[lang] {
			r.v.errorf(RuleLanguageSets, "%s: missing entry for %s", section, lang)
		}
	}
}

// units checks every unit mode.
func (r languageRules) units(cfg *Config) {
	for _, lang := range sortedLanguages(keys(cfg.Units), r.v.specs) {
		if mode := cfg.Units[lang]; !IsUnitMode(mode) {
			r.v.errorf(RuleUnits, "units.%s: %q is not one of %s", lang, mode, join(UnitModes()))
		}
	}
}

// keys returns the languages of a section as a set.
func keys[V any](m map[Language]V) map[Language]bool {
	out := make(map[Language]bool, len(m))
	for lang := range m {
		out[lang] = true
	}
	return out
}
