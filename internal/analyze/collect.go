package analyze

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// oversizedHeadSize is the maximum prefix read from an oversized file to let
// an OversizedSkipper decide whether the run passes over it.
const oversizedHeadSize = 64 << 10

// collectJob is one file to collect, fully or for its declarations only.
type collectJob struct {
	candidate
	full bool
}

// collected is the facts of one collected file.
type collected struct {
	collectJob
	facts Facts
}

// firstRound collects the files in scope fully and the others of the
// selected languages for their declarations only. The files in scope go
// first and the files the run does not measure go last, so a run that runs
// out of time still measures the files in scope.
func firstRound(f found, selected map[config.Language]bool) []collectJob {
	var jobs []collectJob
	for _, c := range f.all {
		if selected[c.lang] {
			jobs = append(jobs, collectJob{candidate: c, full: f.scope[c.path]})
		}
	}
	slices.SortStableFunc(jobs, fullFirst)
	return jobs
}

// fullFirst orders the full jobs before the declaration-only ones, and the
// files the run does not measure last.
func fullFirst(a, b collectJob) int {
	return cmp.Compare(jobRank(a), jobRank(b))
}

func jobRank(j collectJob) int {
	switch {
	case j.full:
		return 0
	case j.measured:
		return 1
	default:
		return 2
	}
}

func countFull(jobs []collectJob) int {
	n := 0
	for _, j := range jobs {
		if j.full {
			n++
		}
	}
	return n
}

// collectAll runs Collect over jobs and indexes the facts by path.
func collectAll(ctx context.Context, pool *workerPool, jobs []collectJob) (map[string]collected, error) {
	done, err := runJobs(ctx, pool, jobs, collectFile(pool.root))
	if err != nil {
		return nil, err
	}
	out := make(map[string]collected, len(done))
	for _, c := range done {
		out[c.path] = c
	}
	return out, nil
}

// mergeFacts replaces the facts of the files collected again.
func mergeFacts(into, more map[string]collected) {
	maps.Copy(into, more)
}

// collectFile reads one file and collects it with the worker's analyzer. A
// file the run does not measure and cannot read or collect, or an oversized
// file whose analyzer recognizes it as skipped from its prefix, adds nothing
// to the project table instead of failing the run.
func collectFile(root string) jobFunc[collectJob, collected] {
	return func(ctx context.Context, analyzers *analyzerSet, job collectJob) (collected, error) {
		facts, err := readAndCollect(ctx, analyzers, root, job)
		if err != nil && job.canSkip(analyzers.get(job.lang), root, err) {
			return collected{collectJob: job, facts: Facts{Path: job.path}}, nil
		}
		if err != nil {
			return collected{}, fmt.Errorf("analyze %s: %w", job.path, err)
		}
		facts.Path = job.path
		return collected{collectJob: job, facts: facts}, nil
	}
}

// canSkip reports whether a failed collect of job is passed over instead of
// failing the run.
func (job collectJob) canSkip(a Analyzer, root string, err error) bool {
	if !job.measured && !stoppedEarly(err) {
		return true
	}
	return job.skipOversized(a, root, err)
}

// skipOversized reports whether err is ErrTooLarge and a recognizes the file
// as skipped from a bounded prefix of the regular file on disk.
func (job collectJob) skipOversized(a Analyzer, root string, err error) bool {
	if !errors.Is(err, regularfile.ErrTooLarge) {
		return false
	}
	skipper, ok := a.(OversizedSkipper)
	if !ok {
		return false
	}
	head, readErr := regularfile.ReadPrefix(filepath.Join(root, filepath.FromSlash(job.path)), oversizedHeadSize)
	if readErr != nil {
		return false
	}
	return skipper.SkipOversized(job.path, head)
}

// readAndCollect reads one file and runs the worker's Collect on it.
func readAndCollect(ctx context.Context, analyzers *analyzerSet, root string, job collectJob) (Facts, error) {
	src, err := regularfile.Read(filepath.Join(root, filepath.FromSlash(job.path)))
	if err != nil {
		return Facts{}, err
	}
	return analyzers.get(job.lang).Collect(ctx, CollectInput{Path: job.path, Src: src, Full: job.full})
}
