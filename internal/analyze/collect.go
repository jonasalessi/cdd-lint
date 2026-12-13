package analyze

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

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
// first, so a run that runs out of time still measures them.
func firstRound(f found, selected map[config.Language]bool) []collectJob {
	var jobs []collectJob
	for _, c := range f.all {
		if selected[c.lang] {
			jobs = append(jobs, collectJob{candidate: c, full: !f.narrowed || f.scope[c.path]})
		}
	}
	slices.SortStableFunc(jobs, fullFirst)
	return jobs
}

// fullFirst orders the full jobs before the declaration-only ones.
func fullFirst(a, b collectJob) int {
	return cmp.Compare(jobRank(a), jobRank(b))
}

func jobRank(j collectJob) int {
	if j.full {
		return 0
	}
	return 1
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

// collectFile reads one file and collects it with the worker's analyzer.
func collectFile(root string) jobFunc[collectJob, collected] {
	return func(ctx context.Context, analyzers *analyzerSet, job collectJob) (collected, error) {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(job.path)))
		if err != nil {
			return collected{}, fmt.Errorf("analyze %s: %w", job.path, err)
		}
		in := CollectInput{Path: job.path, Src: src, Full: job.full}
		facts, err := analyzers.get(job.lang).Collect(ctx, in)
		if err != nil {
			return collected{}, fmt.Errorf("analyze %s: %w", job.path, err)
		}
		facts.Path = job.path
		return collected{collectJob: job, facts: facts}, nil
	}
}
