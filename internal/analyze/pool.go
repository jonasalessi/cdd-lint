package analyze

import (
	"context"
	"errors"
	"io"
	"runtime"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// workerPool runs one job per file in parallel. Analyzers are not safe for
// concurrent use, so each worker builds its own per language and releases
// them all on the way out.
type workerPool struct {
	root      string
	absRoot   string
	languages map[config.Language]languagePlan
}

// jobFunc does one job with the analyzers of the worker that runs it. A
// job the run stopped during returns a context error and is dropped.
type jobFunc[J, R any] func(ctx context.Context, analyzers *analyzerSet, job J) (R, error)

// runJobs does every job and returns the finished results in completion
// order. A job that fails for another reason than the end of the run
// aborts the whole run.
func runJobs[J, R any](ctx context.Context, wp *workerPool, jobs []J, do jobFunc[J, R]) ([]R, error) {
	if len(jobs) == 0 {
		return nil, nil
	}
	workers := min(runtime.GOMAXPROCS(0), len(jobs))
	g, gctx := errgroup.WithContext(ctx)
	// One slot per worker plus the producer, which would otherwise wait for
	// a slot no worker ever releases.
	g.SetLimit(workers + 1)
	queue := make(chan J)
	g.Go(func() error { return produce(gctx, queue, jobs) })
	sink := &results[R]{}
	for range workers {
		g.Go(func() error { return work(gctx, wp, queue, jobRun[J, R]{do: do, emit: sink.add}) })
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return sink.items, nil
}

// results gathers what the workers finish.
type results[R any] struct {
	mu    sync.Mutex
	items []R
}

func (r *results[R]) add(item R) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, item)
}

// jobRun is what one worker does with each job and where it puts the
// result.
type jobRun[J, R any] struct {
	do   jobFunc[J, R]
	emit func(R)
}

// produce feeds the workers until the jobs run out or the run stops.
func produce[J any](ctx context.Context, queue chan<- J, jobs []J) error {
	defer close(queue)
	for _, j := range jobs {
		select {
		case queue <- j:
		case <-ctx.Done():
			return nil
		}
	}
	return nil
}

// work does jobs until the queue closes or the run stops.
func work[J, R any](ctx context.Context, wp *workerPool, queue <-chan J, run jobRun[J, R]) (err error) {
	analyzers := &analyzerSet{pool: wp, built: map[config.Language]Analyzer{}}
	defer func() { err = errors.Join(err, analyzers.close()) }()
	for j := range queue {
		if ctx.Err() != nil {
			return nil
		}
		result, jobErr := run.do(ctx, analyzers, j)
		if jobErr != nil {
			if stoppedEarly(jobErr) || ctx.Err() != nil {
				return nil
			}
			return jobErr
		}
		run.emit(result)
	}
	return nil
}

// analyzerSet is the analyzers of one worker, built on first use.
type analyzerSet struct {
	pool  *workerPool
	built map[config.Language]Analyzer
}

// get returns the worker's analyzer for lang.
func (s *analyzerSet) get(lang config.Language) Analyzer {
	if a, ok := s.built[lang]; ok {
		return a
	}
	plan := s.pool.languages[lang]
	a := plan.newAnalyzer(Options{Root: s.pool.absRoot, InternalPrefixes: plan.prefixes})
	s.built[lang] = a
	return a
}

// close releases the analyzers that hold resources, which for a parser
// binding are outside the Go heap.
func (s *analyzerSet) close() error {
	var errs []error
	for _, a := range s.built {
		if closer, ok := a.(io.Closer); ok {
			errs = append(errs, closer.Close())
		}
	}
	return errors.Join(errs...)
}
