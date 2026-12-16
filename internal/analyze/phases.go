package analyze

import (
	"context"
	"time"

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
// with the tables, unit modes and sides of the selected languages. grace is
// how long the resolve phase runs when the deadline passed during Collect.
type fileAnalysis struct {
	pool       *workerPool
	configured *configuredLanguages
	languages  map[config.Language]languagePlan
	sides      sides
	grace      time.Duration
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
	resolveCtx, cancel := resolveContext(ctx, fa.grace)
	defer cancel()
	return fa.resolveAll(resolveCtx, facts, wanted)
}

// resolveContext is the context of the resolve phase, which every Resolve
// receives. A deadline that passes during the phase stops it, inside a
// Resolve too. One that passed during Collect leaves the phase grace to
// run, so a partial run still reports the collected files it resolves in
// that time.
func resolveContext(ctx context.Context, grace time.Duration) (context.Context, context.CancelFunc) {
	if ctx.Err() != nil {
		return context.WithTimeout(context.WithoutCancel(ctx), grace)
	}
	return context.WithCancel(ctx)
}

// resolveGrace is the time the resolve phase still gets once the timeout
// elapsed during Collect: a tenth of the timeout.
func resolveGrace(timeout time.Duration) time.Duration {
	return timeout / 10
}
