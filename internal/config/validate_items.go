package config

import (
	"regexp"
	"slices"
)

// itemRules checks the items section: V4, V5, V7 and V8.
type itemRules struct{ v *validator }

// check runs the group's rules on cfg.
func (r itemRules) check(cfg *Config) {
	for _, lang := range sortedLanguages(cfg.Items, r.v.specs) {
		patterns := cfg.Items[lang]
		checkDefaultEntry(r.v, "items", lang, patternsOf(patterns))
		r.atLeastOneItem(lang, patterns)
		for _, p := range patterns {
			checkPattern(r.v, "items", lang, p.Pattern)
			r.items(lang, p)
		}
	}
}

// atLeastOneItem requires a language to configure some item.
func (r itemRules) atLeastOneItem(lang Language, patterns PatternItems) {
	for _, p := range patterns {
		if len(p.Items) > 0 {
			return
		}
	}
	r.v.errorf(RuleDefaultEntry, "items.%s: at least one item is required", lang)
}

// items checks every item of one pattern.
func (r itemRules) items(lang Language, p PatternItem) {
	for _, id := range sortedItems(p.Items) {
		r.item(itemAt{lang: lang, pattern: p.Pattern, id: id}, p.Items[id])
	}
}

// itemAt locates one item setting for the messages.
type itemAt struct {
	lang    Language
	pattern string
	id      ItemID
}

func (r itemRules) item(at itemAt, s ItemSetting) {
	switch {
	case !IsItem(at.id):
		r.v.errorf(RuleItemIDs, "items.%s.%q: %q is not one of %s", at.lang, at.pattern, at.id, join(Items()))
	case !r.v.supports(at.lang, at.id):
		r.v.errorf(RuleItemIDs, "items.%s.%q: %s is not supported by %s", at.lang, at.pattern, at.id, at.lang)
	}
	if s.Points < 0 {
		r.v.errorf(RulePoints, "items.%s.%q.%s: points %d must be >= 0", at.lang, at.pattern, at.id, s.Points)
	}
	if !IsSide(s.AppliesTo) {
		r.v.errorf(RuleItemIDs, "items.%s.%q.%s: applies_to %q is not one of %s",
			at.lang, at.pattern, at.id, s.AppliesTo, join(Sides()))
	}
}

// limitRules checks icp-limits and test-icp-limits: V6, V7 and V8.
type limitRules struct{ v *validator }

// check runs the group's rules on cfg.
func (r limitRules) check(cfg *Config) {
	r.section(cfg, "icp-limits", cfg.ICPLimits)
	r.section(cfg, "test-icp-limits", cfg.TestICPLimits)
}

func (r limitRules) section(cfg *Config, section string, limits map[Language]PatternLimits) {
	for _, lang := range sortedLanguages(limits, r.v.specs) {
		checkDefaultEntry(r.v, section, lang, limitPatternsOf(limits[lang]))
		for _, p := range limits[lang] {
			checkPattern(r.v, section, lang, p.Pattern)
			r.limit(cfg.ProjectType, limitAt{section: section, lang: lang, pattern: p.Pattern}, p.Limit)
		}
	}
}

// limitAt locates one limit for the messages.
type limitAt struct {
	section string
	lang    Language
	pattern string
}

func (r limitRules) limit(projectType string, at limitAt, limit int) {
	lo, hi := LimitBand(projectType)
	switch {
	case limit < 1:
		r.v.errorf(RuleLimits, "%s.%s.%q: limit %d must be >= 1", at.section, at.lang, at.pattern, limit)
	case limit < lo || limit > hi:
		r.v.warnf(RuleLimits, "%s.%s.%q: limit %d is outside the %s band %d-%d",
			at.section, at.lang, at.pattern, limit, projectType, lo, hi)
	}
}

// checkDefaultEntry checks that a pattern list exists and opens with ".*".
func checkDefaultEntry(v *validator, section string, lang Language, patterns []string) {
	if len(patterns) == 0 {
		v.errorf(RuleDefaultEntry, "%s.%s: no patterns; a %q entry is required", section, lang, PatternAll)
		return
	}
	if patterns[0] != PatternAll {
		v.errorf(RuleDefaultEntry, "%s.%s: first pattern is %q, must be %q", section, lang, patterns[0], PatternAll)
	}
}

// checkPattern reports a pattern that is not a valid RE2 regex.
func checkPattern(v *validator, section string, lang Language, pattern string) {
	if _, err := regexp.Compile(pattern); err != nil {
		v.errorf(RulePatterns, "%s.%s.%q: invalid regex: %v", section, lang, pattern, err)
	}
}

func patternsOf(p PatternItems) []string {
	out := make([]string, len(p))
	for i, e := range p {
		out[i] = e.Pattern
	}
	return out
}

func limitPatternsOf(p PatternLimits) []string {
	out := make([]string, len(p))
	for i, e := range p {
		out[i] = e.Pattern
	}
	return out
}

// sortedItems returns the keys of m in Items order, unknown ids last.
func sortedItems(m map[ItemID]ItemSetting) []ItemID {
	var out []ItemID
	for _, id := range Items() {
		if _, ok := m[id]; ok {
			out = append(out, id)
		}
	}
	var unknown []string
	for id := range m {
		if !IsItem(id) {
			unknown = append(unknown, string(id))
		}
	}
	slices.Sort(unknown)
	for _, s := range unknown {
		out = append(out, ItemID(s))
	}
	return out
}
