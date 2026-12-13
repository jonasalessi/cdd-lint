package analyze

import (
	"fmt"
	"maps"
	"regexp"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// itemPatterns are the item settings one language configures, pattern by
// pattern, in document order. Every pattern whose regex matches a file
// applies; a later entry merges its settings over the earlier ones.
type itemPatterns struct {
	entries []itemEntry
}

// itemEntry is one compiled "pattern: items" pair.
type itemEntry struct {
	match *regexp.Regexp
	items map[config.ItemID]config.ItemSetting
}

// newItemPatterns compiles the items pattern list of one language.
func newItemPatterns(patterns config.PatternItems) (itemPatterns, error) {
	entries := make([]itemEntry, 0, len(patterns))
	for _, p := range patterns {
		match, err := regexp.Compile(p.Pattern)
		if err != nil {
			return itemPatterns{}, fmt.Errorf("pattern %q: %w", p.Pattern, err)
		}
		entries = append(entries, itemEntry{match: match, items: p.Items})
	}
	return itemPatterns{entries: entries}, nil
}

// For returns the item settings that apply to path. An item absent from
// the result is not configured for that file.
func (ip itemPatterns) For(path string) map[config.ItemID]config.ItemSetting {
	merged := map[config.ItemID]config.ItemSetting{}
	for _, e := range ip.entries {
		if e.match.MatchString(path) {
			maps.Copy(merged, e.items)
		}
	}
	return merged
}

// Configured returns every item that some pattern configures.
func (ip itemPatterns) Configured() []config.ItemID {
	var out []config.ItemID
	for _, id := range config.Items() {
		if ip.configures(id) {
			out = append(out, id)
		}
	}
	return out
}

func (ip itemPatterns) configures(id config.ItemID) bool {
	for _, e := range ip.entries {
		if _, ok := e.items[id]; ok {
			return true
		}
	}
	return false
}

// limitPatterns are the ICP limits one language configures, pattern by
// pattern, in document order. The last matching entry wins.
type limitPatterns struct {
	entries []limitEntry
}

// limitEntry is one compiled "pattern: limit" pair.
type limitEntry struct {
	match *regexp.Regexp
	limit int
}

// newLimitPatterns compiles one icp-limits or test-icp-limits list.
func newLimitPatterns(patterns config.PatternLimits) (limitPatterns, error) {
	entries := make([]limitEntry, 0, len(patterns))
	for _, p := range patterns {
		match, err := regexp.Compile(p.Pattern)
		if err != nil {
			return limitPatterns{}, fmt.Errorf("pattern %q: %w", p.Pattern, err)
		}
		entries = append(entries, limitEntry{match: match, limit: p.Limit})
	}
	return limitPatterns{entries: entries}, nil
}

// For returns the limit of the last pattern matching path, or 0 when none
// does. A validated configuration always opens with config.PatternAll.
func (l limitPatterns) For(path string) int {
	limit := 0
	for _, e := range l.entries {
		if e.match.MatchString(path) {
			limit = e.limit
		}
	}
	return limit
}

// empty reports whether the list has no pattern at all.
func (l limitPatterns) empty() bool {
	return len(l.entries) == 0
}
