package analyze

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ErrTimeout ends a run that hit its time budget, or whose caller canceled
// it, before every file was analyzed. Run returns it wrapped, together with
// the partial RunResult, so a command can print what was measured and still
// exit non-zero.
var ErrTimeout = errors.New("analysis stopped before every file was analyzed")

// Run measures the project under req.Root and returns the weighed report.
//
// Every file a configured language claims feeds the project table of its
// language. The files in scope, every file the include/exclude patterns
// keep without req.Paths, get a full Collect; the others are read for their
// declarations only, except the measured files that hold members of a unit
// in scope. A file the patterns leave out is never in scope. The report
// lists every unit with code in a file in scope, counted whole.
//
// A configured language the registry does not know is rejected up front. An
// unavailable analyzer is rejected only when the files in scope select its
// language. When req.Config.Timeout elapses the result is partial and the
// error wraps ErrTimeout; any other failure aborts the run naming the file.
func Run(ctx context.Context, req Request) (RunResult, error) {
	start := time.Now()
	if req.Config == nil {
		return RunResult{}, errors.New("analyze: no configuration")
	}
	ctx, cancel := withTimeout(ctx, req.Config.Timeout)
	defer cancel()
	root, err := filepath.Abs(req.Root)
	if err != nil {
		return RunResult{}, err
	}
	p, err := newPlan(req)
	if err != nil {
		return RunResult{}, err
	}
	found, err := p.finder.find(ctx, req.Root, req.Paths)
	if err != nil {
		return RunResult{}, err
	}
	if err := p.initializeSelected(ctx, languageSetup{cfg: req.Config, root: root}, found); err != nil {
		if stoppedEarly(err) {
			early := RunResult{Root: req.Root, Warnings: slices.Clone(p.warnings), Elapsed: time.Since(start)}
			return p.stopped(early, 0, len(found.scope))
		}
		return RunResult{}, err
	}
	return p.measure(ctx, measureInput{root: req.Root, absRoot: root, found: found, start: start})
}

// withTimeout bounds ctx by timeout when it is positive.
func withTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return context.WithCancel(ctx)
}

// measureInput is what the analysis phases of one run share.
type measureInput struct {
	root    string
	absRoot string
	found   found
	start   time.Time
}

// measure collects, resolves and scores the files found, then turns the
// outcome into the run result.
func (p *plan) measure(ctx context.Context, in measureInput) (RunResult, error) {
	pool := &workerPool{root: in.root, absRoot: in.absRoot, languages: p.languages}
	analysis, err := p.fileAnalysis(pool).analyzeFiles(ctx, in.found)
	if err != nil {
		return RunResult{}, err
	}
	result := p.resultBuilder().build(analysis, in.found)
	result.Root = in.root
	result.Warnings = append(slices.Clone(p.warnings), in.found.nested...)
	result.Elapsed = time.Since(in.start)
	if ctx.Err() == nil && analysis.missing == 0 {
		return result, nil
	}
	return p.stopped(result, analysis.analyzed, analysis.missing)
}

// stopped marks result partial and returns it with the ErrTimeout error.
func (p *plan) stopped(result RunResult, analyzed, skipped int) (RunResult, error) {
	message := stoppedMessage(p.timeout, analyzed, skipped)
	result.Warnings = append(result.Warnings, message)
	result.Partial = true
	return result, fmt.Errorf("%s: %w", message, ErrTimeout)
}

// stoppedEarly reports whether err is the run ending rather than failing.
func stoppedEarly(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// stoppedMessage says why a run ended early and how much of it finished.
func stoppedMessage(timeout time.Duration, analyzed, skipped int) string {
	if timeout > 0 {
		return fmt.Sprintf("timeout of %s elapsed; %d files analyzed, %d skipped", timeout, analyzed, skipped)
	}
	return fmt.Sprintf("run canceled; %d files analyzed, %d skipped", analyzed, skipped)
}

// enforcementWarnings reports an enforcement setting the pipeline cannot
// honor yet, so the caller prints the report instead of blocking on it.
func enforcementWarnings(e config.Enforcement) []string {
	if !e.BlockOnCI || e.Blocks() {
		return nil
	}
	return []string{fmt.Sprintf("legacy_mode %s is not enforced yet; reporting only", e.LegacyMode)}
}
