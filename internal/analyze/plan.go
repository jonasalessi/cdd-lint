package analyze

import (
	"context"
	"fmt"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// plan is the read-only knowledge a run shares with every phase: the
// configured languages, which files the configuration keeps and which are
// tests, the state of the selected languages and the enforcement settings.
type plan struct {
	configured configuredLanguages
	finder     finder
	sides      sides
	languages  map[config.Language]languagePlan
	timeout    time.Duration
	blocks     bool
	warnings   []string
}

// newPlan indexes the configured registry metadata needed to collect
// candidates. Analyzer-specific state is initialized after collection.
func newPlan(req Request) (*plan, error) {
	configured, err := indexConfigured(req)
	if err != nil {
		return nil, err
	}
	m, s, err := compileFilters(req.Config)
	if err != nil {
		return nil, err
	}
	filter := fileFilter{byExt: configured.byExt, matcher: m}
	return &plan{
		configured: configured,
		finder:     finder{filter: filter, skipUnclaimed: req.SkipUnclaimed},
		sides:      s,
		timeout:    req.Config.Timeout,
		blocks:     req.Config.Enforcement.Blocks(),
		warnings:   enforcementWarnings(req.Config.Enforcement),
	}, nil
}

// compileFilters compiles include, exclude and tests.
func compileFilters(cfg *config.Config) (*matcher, sides, error) {
	m, err := newMatcher(cfg.Include, cfg.Exclude)
	if err != nil {
		return nil, sides{}, fmt.Errorf("analyze: %w", err)
	}
	s, err := newSides(cfg.Tests)
	if err != nil {
		return nil, sides{}, fmt.Errorf("analyze: %w", err)
	}
	return m, s, nil
}

// initializeSelected builds the state of every language the files in scope
// select, or stops before any of it when one of them has no analyzer.
func (p *plan) initializeSelected(ctx context.Context, setup languageSetup, f found) error {
	languages, err := setup.initializeSelected(ctx, p.configured.list, p.configured.selected(f))
	if err != nil {
		return err
	}
	p.languages = languages
	return nil
}

// fileAnalysis returns the collect and resolve phases of the run on pool.
func (p *plan) fileAnalysis(pool *workerPool) fileAnalysis {
	return fileAnalysis{
		pool: pool, configured: &p.configured, languages: p.languages, sides: p.sides,
		grace: resolveGrace(p.timeout),
	}
}

// resultBuilder returns the phase that turns the analysis into the result.
func (p *plan) resultBuilder() resultBuilder {
	return resultBuilder{languages: p.languages, sides: p.sides, blocks: p.blocks}
}
