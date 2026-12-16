package analyze

import (
	"context"
	"fmt"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// languagePlan is the state a selected language shares with every worker.
type languagePlan struct {
	newAnalyzer func(Options) Analyzer
	rules       *rules
	prefixes    []string
}

// languageSetup builds the state of the selected languages from the
// configuration and the absolute root their package detection reads.
type languageSetup struct {
	cfg  *config.Config
	root string
}

// initializeSelected validates every language the files in scope select
// before it builds any language state, so an unavailable language stops the
// run before any file is read.
func (s languageSetup) initializeSelected(
	ctx context.Context,
	configured []Language,
	selected map[config.Language]bool,
) (map[config.Language]languagePlan, error) {
	if err := checkAvailable(configured, selected); err != nil {
		return nil, err
	}
	languages := make(map[config.Language]languagePlan)
	for _, lang := range configured {
		if selected[lang.Spec.ID] {
			state, err := s.initialize(ctx, lang)
			if err != nil {
				return nil, err
			}
			languages[lang.Spec.ID] = state
		}
	}
	return languages, nil
}

// checkAvailable rejects a selected language that has no analyzer yet.
func checkAvailable(configured []Language, selected map[config.Language]bool) error {
	for _, lang := range configured {
		if selected[lang.Spec.ID] && lang.NewAnalyzer == nil {
			return fmt.Errorf("no analyzer for %s yet", lang.Spec.ID)
		}
	}
	return nil
}

// initialize builds the state of one selected language.
func (s languageSetup) initialize(ctx context.Context, lang Language) (languagePlan, error) {
	r, err := newRules(s.cfg, lang.Spec)
	if err != nil {
		return languagePlan{}, err
	}
	prefixes, err := s.internalPrefixes(ctx, lang.Spec)
	if err != nil {
		return languagePlan{}, err
	}
	return languagePlan{newAnalyzer: s.constructor(lang, prefixes), rules: r, prefixes: prefixes}, nil
}

// constructor is how the workers of the run build an analyzer of lang.
func (s languageSetup) constructor(lang Language, prefixes []string) func(Options) Analyzer {
	if lang.NewRun == nil {
		return lang.NewAnalyzer
	}
	return lang.NewRun(Options{Root: s.root, InternalPrefixes: prefixes})
}

// internalPrefixes merges the configured internal package prefixes with the
// ones the language detects under root when auto_detect is on. The result
// is sorted and deduplicated so two runs feed the analyzer the same list.
func (s languageSetup) internalPrefixes(ctx context.Context, spec config.LanguageSpec) ([]string, error) {
	prefixes := slices.Clone(s.cfg.InternalCoupling.Packages)
	if s.cfg.InternalCoupling.AutoDetect && spec.DetectPackages != nil {
		detected, err := spec.DetectPackages(ctx, s.root)
		if err != nil {
			return nil, fmt.Errorf("detect %s packages: %w", spec.ID, err)
		}
		prefixes = append(prefixes, detected...)
	}
	slices.Sort(prefixes)
	return slices.Compact(prefixes), nil
}
