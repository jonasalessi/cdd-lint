package config

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rules returns the issues of Validate(cfg, testSpecs()) that carry rule.
func rules(t *testing.T, cfg *Config, rule string) Issues {
	t.Helper()
	var out Issues
	for _, i := range Validate(cfg, testSpecs()) {
		if i.Rule == rule {
			out = append(out, i)
		}
	}
	return out
}

func assertOnly(t *testing.T, cfg *Config, rule, severity string, contains string) {
	t.Helper()
	issues := Validate(cfg, testSpecs())
	require.NotEmpty(t, issues, "expected a %s finding", rule)
	for _, i := range issues {
		assert.Equal(t, rule, i.Rule, i)
		assert.Equal(t, severity, i.Severity, i)
	}
	assert.Contains(t, issues.String(), contains)
}

func TestValidateValid(t *testing.T) {
	assert.Empty(t, Validate(valid(), testSpecs()))
	assert.Empty(t, Validate(legacyGammaDelta(), testSpecs()))
}

func TestValidateNil(t *testing.T) {
	issues := Validate(nil, testSpecs())
	require.Len(t, issues, 1)
	assert.Equal(t, RuleVersion, issues[0].Rule)
	assert.True(t, issues.HasErrors())
}

func TestValidateAggregates(t *testing.T) {
	cfg := valid()
	cfg.Version = 1
	cfg.ProjectType = "brownfield"
	cfg.Reporter.Format = "html"
	issues := Validate(cfg, testSpecs())
	assert.Len(t, issues, 3, "never fail-fast: %s", issues)
	assert.Len(t, issues.Errors(), 3)
	assert.Empty(t, issues.Warnings())
}

func TestV1Version(t *testing.T) {
	cfg := valid()
	cfg.Version = 1
	assertOnly(t, cfg, RuleVersion, SeverityError, "version: got 1, want 2; run `cdd init --force`")
	cfg.Version = 2
	assert.Empty(t, rules(t, cfg, RuleVersion))
}

func TestV2ProjectType(t *testing.T) {
	cfg := valid()
	cfg.ProjectType = "brownfield"
	issues := rules(t, cfg, RuleProjectType)
	require.Len(t, issues, 1)
	assert.Equal(t, SeverityError, issues[0].Severity)
	assert.Contains(t, issues[0].Message, `"brownfield"`)

	for _, pt := range ProjectTypes() {
		cfg := legacyGammaDelta()
		cfg.ProjectType = pt
		cfg.Enforcement.LegacyMode = ModeStrictAll
		assert.Empty(t, rules(t, cfg, RuleProjectType), pt)
	}
}

func TestV3Languages(t *testing.T) {
	cfg := valid()
	cfg.Items, cfg.ICPLimits, cfg.Units, cfg.TestICPLimits = nil, nil, nil, nil
	assertOnly(t, cfg, RuleLanguages, SeverityError, "at least one language")

	cfg = valid()
	cfg.Items["rust"] = PatternItems{{Pattern: PatternAll, Items: map[ItemID]ItemSetting{ItemLoop: both(1)}}}
	cfg.ICPLimits["rust"] = PatternLimits{{Pattern: PatternAll, Limit: 10}}
	cfg.Units["rust"] = UnitType
	issues := rules(t, cfg, RuleLanguages)
	require.Len(t, issues, 3, "items, units and icp-limits all name the language")
	assert.Contains(t, issues.String(), `items: "rust"`)
	assert.Contains(t, issues.String(), `units: "rust"`)
	assert.Contains(t, issues.String(), `icp-limits: "rust"`)

	assert.Empty(t, rules(t, valid(), RuleLanguages))
	assert.Contains(t, Validate(valid(), nil).String(), `items: "gamma" is not one of`,
		"a language absent from specs is unknown")
}

func TestV4ItemIDs(t *testing.T) {
	cfg := valid()
	cfg.Items[langGamma][0].Items["code_branch"] = both(1)
	assertOnly(t, cfg, RuleItemIDs, SeverityError, `"code_branch" is not one of`)

	cfg = valid()
	cfg.Items[langGamma][0].Items[ItemExceptionHandling] = both(1)
	assertOnly(t, cfg, RuleItemIDs, SeverityError, "exception_handling is not supported by gamma")

	cfg = valid()
	cfg.Items[langGamma][0].Items[ItemLoop] = ItemSetting{Points: 1, AppliesTo: "everywhere"}
	assertOnly(t, cfg, RuleItemIDs, SeverityError, `applies_to "everywhere" is not one of production, test, both`)

	cfg = valid()
	cfg.Items[langGamma][0].Items[ItemLoop] = ItemSetting{Points: 1, AppliesTo: SideTest}
	assert.Empty(t, Validate(cfg, testSpecs()), "a side-only item is fine with tests")
}

func TestV5Points(t *testing.T) {
	cfg := valid()
	cfg.Items[langGamma][0].Items[ItemLoop] = both(-1)
	assertOnly(t, cfg, RulePoints, SeverityError, `items.gamma.".*".loop: points -1 must be >= 0`)

	cfg = valid()
	cfg.Items[langGamma][0].Items[ItemLoop] = both(0)
	assert.Empty(t, Validate(cfg, testSpecs()), "0 points is allowed")
}

func TestV6Limits(t *testing.T) {
	for _, limit := range []int{0, -5} {
		cfg := valid()
		cfg.ICPLimits[langGamma][0].Limit = limit
		assertOnly(t, cfg, RuleLimits, SeverityError, "must be >= 1")
	}
	cfg := valid()
	cfg.TestICPLimits[langGamma][0].Limit = 0
	assertOnly(t, cfg, RuleLimits, SeverityError, `test-icp-limits.gamma.".*": limit 0 must be >= 1`)

	for _, limit := range []int{6, 15} {
		cfg := valid()
		cfg.ICPLimits[langGamma][0].Limit = limit
		assertOnly(t, cfg, RuleLimits, SeverityWarning, "outside the greenfield band 7-14")
		assert.False(t, Validate(cfg, testSpecs()).HasErrors())
	}

	for _, limit := range []int{7, 10, 14} {
		cfg := valid()
		cfg.ICPLimits[langGamma][0].Limit = limit
		assert.Empty(t, rules(t, cfg, RuleLimits), limit)
	}

	cfg = legacyGammaDelta()
	cfg.ICPLimits[langGamma][0].Limit = 41
	assertOnly(t, cfg, RuleLimits, SeverityWarning, "outside the legacy band 20-40")
}

func TestV7Patterns(t *testing.T) {
	cfg := valid()
	cfg.Items[langGamma] = append(cfg.Items[langGamma],
		PatternItem{Pattern: "(", Items: map[ItemID]ItemSetting{ItemLoop: both(1)}})
	assertOnly(t, cfg, RulePatterns, SeverityError, `items.gamma."(": invalid regex`)

	cfg = valid()
	cfg.ICPLimits[langGamma] = append(cfg.ICPLimits[langGamma], PatternLimit{Pattern: "[", Limit: 10})
	assertOnly(t, cfg, RulePatterns, SeverityError, `icp-limits.gamma."[": invalid regex`)

	cfg = valid()
	cfg.Include = []string{RegexPrefix + "("}
	assertOnly(t, cfg, RulePatterns, SeverityError, "include[0]: invalid regex")

	cfg = valid()
	cfg.Exclude = append(cfg.Exclude, " ")
	assertOnly(t, cfg, RulePatterns, SeverityError, "exclude[1]: empty pattern")

	cfg = valid()
	cfg.Tests = append(cfg.Tests, "")
	assertOnly(t, cfg, RulePatterns, SeverityError, "tests[1]: empty pattern")

	cfg = valid()
	cfg.Include = []string{GlobPrefix + "src/**", RegexPrefix + `^src/.*\.go$`, "(unbalanced glob is fine"}
	assert.Empty(t, rules(t, cfg, RulePatterns))
}

func TestV8DefaultEntry(t *testing.T) {
	cfg := valid()
	cfg.Items[langGamma] = PatternItems{}
	issues := Validate(cfg, testSpecs())
	assert.Contains(t, issues.String(), `items.gamma: no patterns`)
	assert.Contains(t, issues.String(), `items.gamma: at least one item is required`)

	cfg = valid()
	cfg.Items[langGamma][0].Pattern = ".*/adapters/.*"
	assertOnly(t, cfg, RuleDefaultEntry, SeverityError, `items.gamma: first pattern is ".*/adapters/.*"`)

	cfg = valid()
	cfg.Items[langGamma][0].Items = map[ItemID]ItemSetting{}
	assertOnly(t, cfg, RuleDefaultEntry, SeverityError, "items.gamma: at least one item is required")

	cfg = valid()
	cfg.Items[langGamma][0].Items = map[ItemID]ItemSetting{ItemLoop: both(1)}
	assert.Empty(t, Validate(cfg, testSpecs()), "one item is enough")

	cfg = valid()
	cfg.ICPLimits[langGamma] = nil
	assertOnly(t, cfg, RuleDefaultEntry, SeverityError, `icp-limits.gamma: no patterns`)

	cfg = valid()
	cfg.TestICPLimits[langGamma][0].Pattern = ".*/adapters/.*"
	assertOnly(t, cfg, RuleDefaultEntry, SeverityError, `test-icp-limits.gamma: first pattern is`)
}

func TestV9LegacyMode(t *testing.T) {
	cfg := valid()
	cfg.Enforcement.LegacyMode = "lenient"
	assertOnly(t, cfg, RuleLegacyMode, SeverityError, `"lenient" is not one of`)

	cfg = valid()
	cfg.Enforcement.LegacyMode = ModeStrictOnNewOnly
	assertOnly(t, cfg, RuleLegacyMode, SeverityError, "greenfield project requires strict_all")

	cfg = legacyGammaDelta()
	cfg.Enforcement.LegacyMode = ModeMeasureOnly
	assertOnly(t, cfg, RuleLegacyMode, SeverityError, "block_on_ci: must be false when legacy_mode is measure_only")
	cfg.Enforcement.BlockOnCI = false
	assert.Empty(t, Validate(cfg, testSpecs()))

	cfg = legacyGammaDelta()
	cfg.Enforcement.LegacyMode = ModeBoyScout
	assertOnly(t, cfg, RuleLegacyMode, SeverityWarning, "boy_scout needs the baseline store")
	assert.False(t, Validate(cfg, testSpecs()).HasErrors())

	for _, mode := range []string{ModeStrictAll, ModeStrictOnNewOnly} {
		cfg := legacyGammaDelta()
		cfg.Enforcement.LegacyMode = mode
		assert.Empty(t, rules(t, cfg, RuleLegacyMode), mode)
	}
}

func TestV10Reporter(t *testing.T) {
	cfg := valid()
	cfg.Reporter.Format = "html"
	assertOnly(
		t,
		cfg,
		RuleReporter,
		SeverityError,
		`reporter.format: "html" is not one of console, json, xml, markdown`,
	)

	for _, f := range ReporterFormats() {
		cfg := valid()
		cfg.Reporter.Format = f
		assert.Empty(t, rules(t, cfg, RuleReporter), f)
	}
}

func TestV11LanguageSets(t *testing.T) {
	cfg := valid()
	cfg.ICPLimits = nil
	assertOnly(t, cfg, RuleLanguageSets, SeverityError, "icp-limits: missing entry for gamma")

	cfg = valid()
	cfg.Units = nil
	assertOnly(t, cfg, RuleLanguageSets, SeverityError, "units: missing entry for gamma")

	cfg = valid()
	cfg.ICPLimits[langAlpha] = PatternLimits{{Pattern: PatternAll, Limit: 10}}
	assertOnly(t, cfg, RuleLanguageSets, SeverityError, "items: missing entry for alpha")

	cfg = valid()
	cfg.TestICPLimits[langAlpha] = PatternLimits{{Pattern: PatternAll, Limit: 10}}
	assertOnly(t, cfg, RuleLanguageSets, SeverityError, "items: missing entry for alpha")

	cfg = valid()
	cfg.TestICPLimits = nil
	assert.Empty(t, Validate(cfg, testSpecs()), "test-icp-limits is optional")
}

func TestV12Timeout(t *testing.T) {
	cfg := valid()
	cfg.Timeout = -time.Second
	assertOnly(t, cfg, RuleTimeout, SeverityError, "timeout: -1s must be >= 0")

	for _, d := range []time.Duration{0, time.Minute} {
		cfg := valid()
		cfg.Timeout = d
		assert.Empty(t, rules(t, cfg, RuleTimeout), d)
	}
}

func TestV13Units(t *testing.T) {
	cfg := valid()
	cfg.Units[langGamma] = "function"
	assertOnly(t, cfg, RuleUnits, SeverityError, `units.gamma: "function" is not one of type, file`)

	for _, mode := range UnitModes() {
		cfg := valid()
		cfg.Units[langGamma] = mode
		assert.Empty(t, Validate(cfg, testSpecs()), mode)
	}
}

func TestV14SettingsThatNeedTests(t *testing.T) {
	cfg := valid()
	cfg.Tests = nil
	assertOnly(t, cfg, RuleTests, SeverityError, "test-icp-limits.gamma: needs the tests globs")

	cfg = valid()
	cfg.Tests, cfg.TestICPLimits = nil, nil
	cfg.Items[langGamma][0].Items[ItemLoop] = ItemSetting{Points: 1, AppliesTo: SideProduction}
	assertOnly(t, cfg, RuleTests, SeverityError, `items.gamma.".*".loop: applies_to production needs the tests globs`)

	cfg = valid()
	cfg.Tests, cfg.TestICPLimits = nil, nil
	assert.Empty(t, Validate(cfg, testSpecs()), "without tests, both-sided items and icp-limits are fine")
}

func TestIssues(t *testing.T) {
	issues := Issues{
		{Rule: RuleLimits, Severity: SeverityWarning, Message: "a"},
		{Rule: RuleVersion, Severity: SeverityError, Message: "b"},
	}
	assert.True(t, issues.HasErrors())
	assert.False(t, issues.Warnings().HasErrors())
	assert.Equal(t, "V6 [warning]: a\nV1 [error]: b", issues.String())
	assert.Equal(t, "V1 [error]: b", issues.Errors().String())
}

func TestRoundTrip(t *testing.T) {
	for name, cfg := range goldenConfigs() {
		t.Run(name, func(t *testing.T) {
			for _, patterns := range cfg.Items {
				require.Len(t, patterns, 3)
			}
			out, err := Render(cfg, testSpecs())
			require.NoError(t, err)
			parsed, err := Parse(bytes.NewReader(out))
			require.NoError(t, err)
			assert.False(t, Validate(parsed, testSpecs()).HasErrors(), Validate(parsed, testSpecs()))
			assert.Equal(t, cfg, parsed)

			again, err := Render(parsed, testSpecs())
			require.NoError(t, err)
			assert.Equal(t, string(out), string(again), "render is stable")
		})
	}
}
