package analyze

import (
	"fmt"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// rules answer, for one language, how a unit is weighed and limited. They
// are built once per run and only read afterwards.
type rules struct {
	spec       config.LanguageSpec
	mode       config.UnitMode
	items      itemPatterns
	limits     limitPatterns
	testLimits limitPatterns
}

// newRules compiles the pattern lists cfg holds for spec's language.
func newRules(cfg *config.Config, spec config.LanguageSpec) (*rules, error) {
	id := spec.ID
	items, err := newItemPatterns(cfg.Items[id])
	if err != nil {
		return nil, fmt.Errorf("items.%s: %w", id, err)
	}
	limits, err := newLimitPatterns(cfg.ICPLimits[id])
	if err != nil {
		return nil, fmt.Errorf("icp-limits.%s: %w", id, err)
	}
	testLimits, err := newLimitPatterns(cfg.TestICPLimits[id])
	if err != nil {
		return nil, fmt.Errorf("test-icp-limits.%s: %w", id, err)
	}
	r := &rules{spec: spec, mode: cfg.Units[id], items: items, limits: limits, testLimits: testLimits}
	return r, nil
}

// limitFor returns the limit of a unit declared in path on side: the test
// limit for a test unit when the language has one, else the production
// limit.
func (r *rules) limitFor(path string, side config.Side) int {
	if side == config.SideTest && !r.testLimits.empty() {
		return r.testLimits.For(path)
	}
	return r.limits.For(path)
}

// appliesTo reports whether an item with the given applies_to counts on
// side.
func appliesTo(setting config.ItemSetting, side config.Side) bool {
	return setting.AppliesTo == config.SideBoth || setting.AppliesTo == "" || setting.AppliesTo == side
}
