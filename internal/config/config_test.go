package config

import (
	"flag"
	"os"
	"path/filepath"
	"time"
)

// update rewrites the golden files from the fixtures below; UPDATE_GOLDEN=1
// does the same.
var update = flag.Bool("update", false, "rewrite golden files")

func updateGolden() bool {
	return *update || os.Getenv("UPDATE_GOLDEN") == "1"
}

const (
	goldenGreenfield = "greenfield-alpha-beta"
	goldenLegacy     = "legacy-gamma-delta"
)

func goldenPath(name string) string {
	return filepath.Join("testdata", "golden", name+".yaml")
}

// goldenConfigs pairs every golden file with the Config that produces it.
func goldenConfigs() map[string]*Config {
	return map[string]*Config{
		goldenGreenfield: greenfieldAlphaBeta(),
		goldenLegacy:     legacyGammaDelta(),
	}
}

// both is an item setting for both sides.
func both(points int) ItemSetting {
	return ItemSetting{Points: points, AppliesTo: SideBoth}
}

// allAt sets every item of items to points.
func allAt(items []ItemID, points int) map[ItemID]ItemSetting {
	out := make(map[ItemID]ItemSetting, len(items))
	for _, id := range items {
		out[id] = both(points)
	}
	return out
}

// limits is the same pattern list of limits for one language.
func limits(all int, adapters, dto string, dtoLimit int) PatternLimits {
	return PatternLimits{
		{Pattern: PatternAll, Limit: all},
		{Pattern: adapters, Limit: all - 1},
		{Pattern: dto, Limit: dtoLimit},
	}
}

func greenfieldAlphaBeta() *Config {
	alpha := allAt(alphaItems[:10], 1)
	alpha[ItemFunctionArgument] = ItemSetting{Points: 1, AppliesTo: SideProduction}
	return &Config{
		Version:     SchemaVersion,
		ProjectType: ProjectGreenfield,
		Units:       map[Language]UnitMode{langAlpha: UnitType, langBeta: UnitFile},
		Items: map[Language]PatternItems{
			langAlpha: {
				{Pattern: PatternAll, Items: alpha},
				{Pattern: ".*/adapters/.*", Items: map[ItemID]ItemSetting{ItemContextualCoupling: both(0)}},
				{
					Pattern: `.*Dto\.java`,
					Items:   map[ItemID]ItemSetting{ItemContextualCoupling: both(0), ItemLoop: both(2)},
				},
			},
			langBeta: {
				{Pattern: PatternAll, Items: allAt(betaItems[:5], 1)},
				{Pattern: ".*/adapters/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(0)}},
				{Pattern: `.*Dto\.kt`, Items: map[ItemID]ItemSetting{ItemLoop: both(0)}},
			},
		},
		ICPLimits: map[Language]PatternLimits{
			langAlpha: limits(7, ".*/adapters/.*", `.*Dto\.java`, 14),
			langBeta:  limits(7, ".*/adapters/.*", `.*Dto\.kt`, 14),
		},
		TestICPLimits: map[Language]PatternLimits{
			langAlpha: {{Pattern: PatternAll, Limit: 10}},
			langBeta:  {{Pattern: PatternAll, Limit: 10}},
		},
		Tests:       []string{"**/src/test/**"},
		Enforcement: Enforcement{BlockOnCI: true, LegacyMode: ModeStrictAll},
		Timeout:     DefaultTimeout(),
		Reporter:    Reporter{Format: FormatConsole},
		InternalCoupling: InternalCoupling{
			AutoDetect: true,
			Packages:   []string{"com.acme.billing"},
		},
		Include: []string{},
		Exclude: []string{"**/build/**", "**/target/**"},
	}
}

func legacyGammaDelta() *Config {
	return &Config{
		Version:     SchemaVersion,
		ProjectType: ProjectLegacy,
		Units:       map[Language]UnitMode{langGamma: UnitType, langDelta: UnitFile},
		Items: map[Language]PatternItems{
			langGamma: {
				{Pattern: PatternAll, Items: allAt(gammaItems[:4], 1)},
				{Pattern: ".*/adapters/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(2)}},
				{Pattern: ".*/usecase/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(0)}},
			},
			langDelta: {
				{Pattern: PatternAll, Items: allAt(deltaItems, 1)},
				{Pattern: ".*/adapters/.*", Items: map[ItemID]ItemSetting{ItemLoop: both(2)}},
				{Pattern: ".*/usecase/.*", Items: map[ItemID]ItemSetting{ItemOptionalChaining: both(0)}},
			},
		},
		ICPLimits: map[Language]PatternLimits{
			langGamma: limits(25, ".*/adapters/.*", ".*/usecase/.*", 30),
			langDelta: limits(25, ".*/adapters/.*", ".*/usecase/.*", 30),
		},
		Tests:       []string{},
		Enforcement: Enforcement{BlockOnCI: true, LegacyMode: ModeStrictOnNewOnly},
		Timeout:     90 * time.Minute,
		Reporter:    Reporter{Format: FormatConsole},
		InternalCoupling: InternalCoupling{
			AutoDetect: true,
			Packages:   []string{"github.com/acme/billing", "@app/"},
		},
		Include: []string{},
		Exclude: []string{"**/vendor/**", "**/node_modules/**", "**/dist/**"},
	}
}

// valid returns a minimal configuration that passes every rule without
// warnings, shaped like the one cdd init writes for a single language; the
// validation tests mutate it.
func valid() *Config {
	return &Config{
		Version:     SchemaVersion,
		ProjectType: ProjectGreenfield,
		Units:       map[Language]UnitMode{langGamma: UnitType},
		Items: map[Language]PatternItems{
			langGamma: {{Pattern: PatternAll, Items: allAt(gammaItems, 1)}},
		},
		ICPLimits: map[Language]PatternLimits{
			langGamma: {{Pattern: PatternAll, Limit: DefaultLimit(ProjectGreenfield)}},
		},
		TestICPLimits: map[Language]PatternLimits{
			langGamma: {{Pattern: PatternAll, Limit: 10}},
		},
		Tests:       []string{"**/*_test.go"},
		Enforcement: Enforcement{BlockOnCI: true, LegacyMode: ModeStrictAll},
		Timeout:     DefaultTimeout(),
		Reporter:    Reporter{Format: FormatConsole},
		InternalCoupling: InternalCoupling{
			AutoDetect: true,
			Packages:   []string{"github.com/acme/api"},
		},
		Include: []string{},
		Exclude: []string{"**/vendor/**"},
	}
}
