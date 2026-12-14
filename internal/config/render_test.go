package config

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{0, "0s"},
		{30 * time.Second, "30s"},
		{5 * time.Minute, "5m"},
		{90 * time.Minute, "1h30m"},
		{2 * time.Hour, "2h"},
		{time.Hour + 30*time.Minute + 15*time.Second, "1h30m15s"},
		{500 * time.Millisecond, "500ms"},
		{-time.Minute, "-1m"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, formatDuration(tt.in), tt.in)
		if tt.in >= 0 {
			d, err := time.ParseDuration(tt.want)
			require.NoError(t, err)
			assert.Equal(t, tt.in, d, "must read back")
		}
	}
}

func TestFormatSetting(t *testing.T) {
	assert.Equal(t, "1", formatSetting(both(1)))
	assert.Equal(t, "0", formatSetting(ItemSetting{Points: 0}))
	assert.Equal(t, "{points: 2, applies_to: test}", formatSetting(ItemSetting{Points: 2, AppliesTo: SideTest}))
}

func TestQuote(t *testing.T) {
	assert.Equal(t, `"**/*_test.go"`, quote("**/*_test.go"))
	assert.Equal(t, `".*Dto\\.java"`, quote(`.*Dto\.java`))
	assert.Equal(t, `"say \"hi\""`, quote(`say "hi"`))
}

func TestRenderNil(t *testing.T) {
	_, err := Render(nil, testSpecs())
	require.Error(t, err)
}

func TestRenderGolden(t *testing.T) {
	for name, cfg := range goldenConfigs() {
		t.Run(name, func(t *testing.T) {
			got, err := Render(cfg, testSpecs())
			require.NoError(t, err)
			path := goldenPath(name)
			if updateGolden() {
				require.NoError(t, os.WriteFile(path, got, 0o644))
			}
			want, err := os.ReadFile(path)
			require.NoError(t, err, "run go test ./internal/config -update to create it")
			assert.Equal(t, string(want), string(got))
		})
	}
}

func TestRenderLayout(t *testing.T) {
	out, err := Render(greenfieldAlphaBeta(), testSpecs())
	require.NoError(t, err)
	s := string(out)

	assert.True(t, strings.HasPrefix(s, "# Cognitive Driven Development (CDD) Configuration — schema v2"))
	assert.Contains(t, s, "\nversion: 2\n")
	assert.Contains(t, s, "\nproject_type: greenfield\n")
	assert.Contains(t, s, "\nunits:\n  alpha: type\n  beta: file\n")
	assert.Contains(t, s, "\ntimeout: 5m\n", "never 5m0s")
	assert.Contains(t, s, "\n  outputFile: null\n")
	assert.Contains(t, s, "\n  packages:\n    - \"com.acme.billing\"\n")
	assert.Contains(t, s, "\ninclude: []\n")
	assert.Contains(t, s, "\ntests:\n  - \"**/src/test/**\"\n")
	assert.Contains(t, s, "\ntest-icp-limits:\n  alpha:\n    \".*\": 10\n")
	assert.Contains(t, s, "\n    # \".*/adapters/.*\": 8\n    # \".*Dto\\\\.java\": 20\n")
	assert.Contains(t, s, "# format: The output style. Supported: console, json, xml, markdown")

	lines := strings.Split(s, "\n")
	start := indexOf(lines, `    ".*":`)
	require.GreaterOrEqual(t, start, 0)
	assert.Regexp(t, `^      conditional_branch: 1 +# alpha conditional_branch$`, lines[start+1])
	assert.Regexp(t, `^      function_argument: \{points: 1, applies_to: production\} +# alpha function_argument$`,
		lines[start+9])
	assert.Regexp(t, `^      # framework_coupling: 1 +# alpha framework_coupling$`, lines[start+11],
		"a supported item left out is written as a comment")
	assert.Equal(t, strings.Index(lines[start+1], "#"), strings.Index(lines[start+9], "#"), "comments align")
	assert.Equal(t, `    ".*/adapters/.*":`, lines[start+14])
	assert.Regexp(t, `^      contextual_coupling: 0 +#`, lines[start+15])
}

func TestRenderAnItemWithoutADescriptionHasNoComment(t *testing.T) {
	gamma := gammaSpec()
	delete(gamma.Descriptions, ItemLoop)

	out, err := Render(valid(), []LanguageSpec{gamma})

	require.NoError(t, err)
	s := string(out)
	assert.Contains(t, s, "\n      loop: 1\n", "no padding and no comment")
	assert.Regexp(t, `\n      switch_case: 1 +# gamma switch_case\n`, s, "the described items keep theirs")
}

func TestRenderEmptyListsAndOutputFile(t *testing.T) {
	cfg := valid()
	out := "report.json"
	cfg.Reporter.OutputFile = &out
	cfg.InternalCoupling.Packages = nil
	cfg.Exclude = nil
	cfg.Tests, cfg.TestICPLimits = nil, nil
	cfg.Include = []string{"src/**"}
	cfg.Timeout = 0

	got, err := Render(cfg, testSpecs())
	require.NoError(t, err)
	s := string(got)
	assert.Contains(t, s, "\n  outputFile: \"report.json\"\n")
	assert.Contains(t, s, "\n  packages: []\n")
	assert.Contains(t, s, "\nexclude: []\n")
	assert.Contains(t, s, "\ntests: []\n")
	assert.Contains(t, s, "\n# test-icp-limits:\n")
	assert.Contains(t, s, "\ninclude:\n  - \"src/**\"\n")
	assert.Contains(t, s, "\ntimeout: 0s\n")
	assert.True(t, strings.HasSuffix(s, "\n"), "file ends with one newline")
	assert.False(t, strings.HasSuffix(s, "\n\n"))
}

func TestRenderLimitExamplesFollowFirstLanguage(t *testing.T) {
	got, err := Render(legacyGammaDelta(), testSpecs())
	require.NoError(t, err)
	s := string(got)
	assert.Equal(t, 1, strings.Count(s, `# ".*/adapters/.*": 8`), "one example, under the first language")
	assert.NotContains(t, s, "Dto", "the DTO example belongs to alpha, which is not configured")
}

func TestFormatList(t *testing.T) {
	assert.Equal(t, " []", formatList(nil, 2))
	assert.Equal(t, "\n  - \"a\"\n  - \"b\"", formatList([]string{"a", "b"}, 2))
	assert.Equal(t, "\n    - \"a\"", formatList([]string{"a"}, 4))
}

func TestRenderSkipsUnknownLanguages(t *testing.T) {
	cfg := valid()
	cfg.Items["rust"] = PatternItems{{Pattern: PatternAll}}
	got, err := Render(cfg, testSpecs())
	require.NoError(t, err)
	assert.NotContains(t, string(got), "rust")
}

func TestRenderFollowsSpecsOrder(t *testing.T) {
	cfg := greenfieldAlphaBeta()
	reversed := []LanguageSpec{betaSpec(), alphaSpec()}
	got, err := Render(cfg, reversed)
	require.NoError(t, err)
	s := string(got)
	assert.Less(t, strings.Index(s, "\n  beta:\n"), strings.Index(s, "\n  alpha:\n"))
	assert.NotContains(t, s, `# ".*Dto\\.java": 20`, "the limit examples follow the first rendered language")
}

func indexOf(lines []string, want string) int {
	for i, l := range lines {
		if l == want {
			return i
		}
	}
	return -1
}
