package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestRunEvaluatesTheBlockingOutcome(t *testing.T) {
	tests := map[string]struct {
		counts      map[config.ItemID]int
		enforcement config.Enforcement
		blocked     bool
	}{
		"no violations never block": {
			enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
		},
		"non-blocking enforcement warns": {
			counts:      map[config.ItemID]int{config.ItemConditionalBranch: 11},
			enforcement: config.Enforcement{LegacyMode: config.ModeMeasureOnly},
		},
		"blocking enforcement fails": {
			counts:      map[config.ItemID]int{config.ItemConditionalBranch: 11},
			enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
			blocked:     true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"a.alpha": "a"})
			cfg := testConfig(langAlpha)
			cfg.Enforcement = tt.enforcement
			alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", tt.counts)}

			got, err := run(t, root, cfg, alpha)

			require.NoError(t, err)
			assert.Equal(t, tt.blocked, got.Blocked)
		})
	}
}

func TestRunWarnsAboutAnEnforcementModeItCannotHonorYet(t *testing.T) {
	tests := map[string]struct {
		enforcement config.Enforcement
		warning     string
	}{
		config.ModeStrictAll: {
			enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
		},
		config.ModeStrictOnNewOnly: {
			enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictOnNewOnly},
			warning:     "legacy_mode strict_on_new_only is not enforced yet; reporting only",
		},
		config.ModeBoyScout: {
			enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeBoyScout},
			warning:     "legacy_mode boy_scout is not enforced yet; reporting only",
		},
		config.ModeMeasureOnly: {
			enforcement: config.Enforcement{LegacyMode: config.ModeMeasureOnly},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"a.alpha": "a"})
			cfg := testConfig(langAlpha)
			cfg.Enforcement = tt.enforcement
			alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

			got, err := run(t, root, cfg, alpha)

			require.NoError(t, err)
			if tt.warning == "" {
				assert.Empty(t, got.Warnings)
				return
			}
			assert.Equal(t, []string{tt.warning}, got.Warnings)
		})
	}
}

func TestEnforcementBlocksOnlyUnderStrictAll(t *testing.T) {
	tests := []struct {
		enforcement config.Enforcement
		blocks      bool
	}{
		{config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll}, true},
		{config.Enforcement{BlockOnCI: false, LegacyMode: config.ModeStrictAll}, false},
		{config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictOnNewOnly}, false},
		{config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeBoyScout}, false},
		{config.Enforcement{BlockOnCI: false, LegacyMode: config.ModeMeasureOnly}, false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.blocks, tt.enforcement.Blocks(), tt.enforcement)
	}
}
