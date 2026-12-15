// Package config defines the cdd.config.yaml contract (schema v2): the Go
// types, the vocabulary of ids the file may use, and the three operations
// every command needs on it: Render, Load and Validate.
package config

import "time"

// Language is a canonical language id, see LanguageSpec.
type Language string

// ItemID is a canonical ICP item id, see Items.
type ItemID string

// ConstructID names a construct of the construct family table.
type ConstructID string

// Side says whether a unit is production or test code; as an applies_to
// value, SideBoth means both.
type Side string

// UnitMode is what one unit of a language is: a top-level type or a file.
type UnitMode string

// Config mirrors cdd.config.yaml. Map keys are languages; the pattern lists
// inside keep document order because the last matching pattern wins.
type Config struct {
	Version          int                        `yaml:"version"`
	ProjectType      string                     `yaml:"project_type"`
	Units            map[Language]UnitMode      `yaml:"units"`
	Items            map[Language]PatternItems  `yaml:"items"`
	ICPLimits        map[Language]PatternLimits `yaml:"icp-limits"`
	TestICPLimits    map[Language]PatternLimits `yaml:"test-icp-limits"`
	Tests            []string                   `yaml:"tests"`
	Enforcement      Enforcement                `yaml:"enforcement"`
	Timeout          time.Duration              `yaml:"timeout"`
	Reporter         Reporter                   `yaml:"reporter"`
	InternalCoupling InternalCoupling           `yaml:"internal_coupling"`
	Include          []string                   `yaml:"include"`
	Exclude          []string                   `yaml:"exclude"`
}

// PatternItems is the ordered list of file patterns and their item settings
// for one language. The last match wins and merges over the earlier ones.
type PatternItems []PatternItem

// PatternItem configures the items of the files matching Pattern. An item
// that is absent from Items is not configured for those files.
type PatternItem struct {
	Pattern string
	Items   map[ItemID]ItemSetting
}

// ItemSetting is the points and the side of one configured item. In YAML it
// is `item_id: 1` or `item_id: {points: 1, applies_to: production}`.
type ItemSetting struct {
	Points    int
	AppliesTo Side
}

// PatternLimits is the ordered list of file patterns and their ICP limit for
// one language.
type PatternLimits []PatternLimit

// PatternLimit is the ICP limit for the units inside files matching Pattern.
type PatternLimit struct {
	Pattern string
	Limit   int
}

// Enforcement says what happens when a unit is above its limit.
type Enforcement struct {
	BlockOnCI  bool   `yaml:"block_on_ci"`
	LegacyMode string `yaml:"legacy_mode"`
}

// Blocks reports whether a violation must fail the run. Only strict_all is
// enforced today: strict_on_new_only and boy_scout need the git history and
// the baseline store, neither of which exists yet, and measure_only never
// blocks. A run whose block_on_ci is set while Blocks is false reports the
// violations without failing on them.
func (e Enforcement) Blocks() bool {
	return e.BlockOnCI && e.LegacyMode == ModeStrictAll
}

// Reporter selects the report format and destination. A nil OutputFile
// means stdout.
type Reporter struct {
	Format     string  `yaml:"format"`
	OutputFile *string `yaml:"outputFile"`
}

// InternalCoupling defines which package prefixes count as internal.
type InternalCoupling struct {
	AutoDetect bool     `yaml:"auto_detect"`
	Packages   []string `yaml:"packages"`
}
