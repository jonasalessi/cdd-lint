package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadGolden(t *testing.T) {
	for name, want := range goldenConfigs() {
		t.Run(name, func(t *testing.T) {
			got, err := Load(goldenPath(name))
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "nope.yaml"))
	require.Error(t, err)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestLoadBadYAMLNamesPathAndLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cdd.config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("version: 2\nproject_type: [\n"), 0o644))
	_, err := Load(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), path)
	assert.Contains(t, err.Error(), "line")
}

// header is the required part of a document, without items and icp-limits.
const header = "version: 2\nproject_type: greenfield\nunits: {alpha: type}\n" +
	"enforcement: {block_on_ci: true, legacy_mode: strict_all}\nreporter: {format: console}\n"

func TestParseKeepsPatternOrder(t *testing.T) {
	doc := header + `
items:
  alpha:
    ".*/z/.*": {loop: 1}
    ".*": {loop: 1, switch_case: 0, function_argument: {points: 2, applies_to: production}}
    ".*/a/.*": {loop: {points: 3}}
icp-limits:
  alpha:
    ".*/z/.*": 3
    ".*": 10
    ".*/a/.*": 7
`
	cfg, err := Parse(strings.NewReader(doc))
	require.NoError(t, err)
	assert.Equal(t, PatternItems{
		{Pattern: ".*/z/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(1)}},
		{Pattern: PatternAll, Items: map[ItemID]ItemSetting{
			ItemLoop:             both(1),
			ItemSwitchCase:       both(0),
			ItemFunctionArgument: {Points: 2, AppliesTo: SideProduction},
		}},
		{Pattern: ".*/a/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(3)}},
	}, cfg.Items[langAlpha])
	assert.Equal(t, PatternLimits{
		{Pattern: ".*/z/.*", Limit: 3},
		{Pattern: PatternAll, Limit: 10},
		{Pattern: ".*/a/.*", Limit: 7},
	}, cfg.ICPLimits[langAlpha])
}

func TestParseRefusesAnOlderSchemaFirst(t *testing.T) {
	doc := "version: 1\nmetrics:\n  alpha:\n    \".*\": {code_branch: 1.0}\n"
	_, err := Parse(strings.NewReader(doc))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "run `cdd init --force`", "one clear message, not a list of unknown keys")
}

func TestParsePassesAReadFailureOn(t *testing.T) {
	diskGone := errors.New("disk gone")
	_, err := Parse(iotest.ErrReader(diskGone))
	require.ErrorIs(t, err, diskGone)
}

func TestParseErrors(t *testing.T) {
	limits := "icp-limits: {alpha: {\".*\": 7}}\n"
	items := "items: {alpha: {\".*\": {loop: 1}}}\n"
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"empty document", "", "empty document"},
		{"not a mapping", "- a\n", "expected a mapping of settings"},
		{"unknown top-level key", header + items + limits + "limit: 10\n", "field limit not found"},
		{"old metrics key", header + limits + "metrics: {}\n", "field metrics not found"},
		{"unknown nested key", header + items + limits + "internal_coupling:\n  color: red\n", "field color not found"},
		{"missing version", "project_type: greenfield\n", `missing required key "version"`},
		{"missing units", "version: 2\nproject_type: greenfield\n" + items + limits, `missing required key "units"`},
		{"missing items", header + limits, `missing required key "items"`},
		{"items language is a list", header + "items:\n  alpha:\n    - loop\n", "expected a mapping of patterns"},
		{"limits language is a scalar", header + "icp-limits:\n  alpha: 10\n", "expected a mapping of patterns"},
		{
			"duplicate pattern",
			header + "items:\n  alpha:\n    \".*\": {loop: 1}\n    \".*\": {switch_case: 1}\n",
			`pattern ".*" already defined`,
		},
		{"duplicate item", header + "items:\n  alpha:\n    \".*\":\n      loop: 1\n      loop: 2\n", "already defined"},
		{"points is not a number", header + "items:\n  alpha:\n    \".*\": {loop: heavy}\n", "heavy"},
		{"points is a fraction", header + "items:\n  alpha:\n    \".*\": {loop: 0.5}\n", "0.5"},
		{
			"unknown item setting key",
			header + "items:\n  alpha:\n    \".*\": {loop: {points: 1, weight: 2}}\n",
			`line 8: unknown item setting "weight"`,
		},
		{
			"item setting without points",
			header + "items:\n  alpha:\n    \".*\": {loop: {applies_to: test}}\n",
			"points is required",
		},
		{"limit is not a number", header + "icp-limits:\n  alpha:\n    \".*\": ten\n", "ten"},
		{"limit is a fraction", header + "icp-limits:\n  alpha:\n    \".*\": 1.9\n", `limit "1.9" must be an integer`},
		{
			"item without points",
			header + "items:\n  alpha:\n    \".*\":\n      loop:\n",
			`line 9: item "loop" has no points`,
		},
		{
			"points without a value",
			header + "items:\n  alpha:\n    \".*\": {loop: {points: }}\n",
			"line 8: points is missing",
		},
		{"timeout is not a duration", header + "timeout: soon\n", "soon"},
		{"version is not a number", "version: one\n", "line 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.doc))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestParseNullSections(t *testing.T) {
	cfg, err := Parse(strings.NewReader(header + "items:\n  alpha:\nicp-limits:\n  alpha:\n"))
	require.NoError(t, err)
	assert.Empty(t, cfg.Items[langAlpha])
	assert.Empty(t, cfg.ICPLimits[langAlpha])
	assert.Nil(t, cfg.Reporter.OutputFile)
}

func TestParseOutputFile(t *testing.T) {
	doc := strings.Replace(
		header,
		"reporter: {format: console}",
		"reporter:\n  format: json\n  outputFile: out.json",
		1,
	)
	cfg, err := Parse(strings.NewReader(doc + "items: {}\nicp-limits: {}\n"))
	require.NoError(t, err)
	require.NotNil(t, cfg.Reporter.OutputFile)
	assert.Equal(t, "out.json", *cfg.Reporter.OutputFile)
}
