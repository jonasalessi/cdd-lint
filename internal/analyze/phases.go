package analyze

import (
	"context"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// analysis is the outcome of the collect and resolve phases.
type analysis struct {
	facts    map[string]collected
	resolved []resolvedFile
	tables   map[config.Language]*Table
	// analyzed counts the resolved files; missing counts the files that
	// needed a full Collect the run did not finish.
	analyzed, missing int
}

// fileAnalysis runs the collect and resolve phases on the workers of pool,
// with the tables, unit modes and sides of the selected languages.
type fileAnalysis struct {
	pool       *workerPool
	configured *configuredLanguages
	languages  map[config.Language]languagePlan
	sides      sides
}

// analyzeFiles collects every file of the selected languages, builds the
// project tables and resolves the fully collected files.
func (fa fileAnalysis) analyzeFiles(ctx context.Context, f found) (analysis, error) {
	jobs := firstRound(f, fa.configured.selected(f))
	facts, err := collectAll(ctx, fa.pool, jobs)
	if err != nil {
		return analysis{}, err
	}
	wanted := countFull(jobs)
	if f.narrowed {
		extra := secondRound(facts, f.scope)
		wanted += len(extra)
		more, err := collectAll(ctx, fa.pool, extra)
		if err != nil {
			return analysis{}, err
		}
		mergeFacts(facts, more)
	}
	return fa.resolveAll(resolveContext(ctx), facts, wanted)
}

// resolveContext is the context of the resolve phase, which every Resolve
// receives. A deadline that passes during the phase stops it, inside a
// Resolve too. One that passed during Collect does not stop it, so a
// partial run still reports the files it collected.
func resolveContext(ctx context.Context) context.Context {
	if ctx.Err() != nil {
		return context.WithoutCancel(ctx)
	}
	return ctx
}
