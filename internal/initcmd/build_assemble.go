package initcmd

import "github.com/jonasalessi/cdd-lint/internal/config"

// assemble lays the normalized answers out as the configuration document.
func assemble(
	a Answers,
	items map[config.Language]map[config.ItemID]config.ItemSetting,
	specs []config.LanguageSpec,
) *config.Config {
	cfg := &config.Config{
		Version:     config.SchemaVersion,
		ProjectType: a.ProjectType,
		Units:       map[config.Language]config.UnitMode{},
		Items:       map[config.Language]config.PatternItems{},
		ICPLimits:   map[config.Language]config.PatternLimits{},
		Enforcement: config.Enforcement{
			BlockOnCI:  a.LegacyMode != config.ModeMeasureOnly,
			LegacyMode: a.LegacyMode,
		},
		Timeout:          a.Timeout,
		Reporter:         config.Reporter{Format: config.FormatConsole},
		InternalCoupling: config.InternalCoupling{AutoDetect: true, Packages: a.Packages},
		Include:          []string{},
		Tests:            testGlobs(a, specs),
		Exclude:          excludes(a, specs),
	}
	for _, lang := range a.Languages {
		spec, _ := config.FindSpec(specs, lang)
		addLanguage(cfg, a, spec, items[lang])
	}
	return cfg
}

// addLanguage writes the unit mode, items and limits of one language.
func addLanguage(cfg *config.Config, a Answers, spec config.LanguageSpec, items map[config.ItemID]config.ItemSetting) {
	id := spec.ID
	cfg.Units[id] = spec.Defaults.Unit
	cfg.Items[id] = config.PatternItems{{Pattern: config.PatternAll, Items: items}}
	cfg.ICPLimits[id] = onePattern(a.Limit)
	if testLimit := testLimitFor(a, spec); testLimit > 0 {
		if cfg.TestICPLimits == nil {
			cfg.TestICPLimits = map[config.Language]config.PatternLimits{}
		}
		cfg.TestICPLimits[id] = onePattern(testLimit)
	}
}

// onePattern is a limit list with limit for every file.
func onePattern(limit int) config.PatternLimits {
	return config.PatternLimits{{Pattern: config.PatternAll, Limit: limit}}
}

// testLimitFor is the language's default test limit for a greenfield
// project. A legacy project has none: its production limit applies to
// tests. Without test globs there is no test limit either.
func testLimitFor(a Answers, spec config.LanguageSpec) int {
	if a.ProjectType != config.ProjectGreenfield || len(spec.Defaults.Tests) == 0 {
		return 0
	}
	return spec.Defaults.TestLimit
}
