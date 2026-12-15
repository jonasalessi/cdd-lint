package analyze

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestRunPathsCanceledContextStopsCollection(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha"}

	got, err := Run(ctx, Request{
		Root:      t.TempDir(),
		Config:    testConfig(langAlpha),
		Languages: []Language{alpha.language()},
		Paths:     []string{"missing.alpha"},
	})

	require.ErrorIs(t, err, ErrTimeout)
	assert.True(t, got.Partial)
}

func TestRunScanTimeoutCancelsPackageDetection(t *testing.T) {
	root := writeTree(t, map[string]string{"src/a.alpha": "a"})
	cfg := testConfig(langAlpha)
	cfg.Timeout = 20 * time.Millisecond
	cfg.InternalCoupling.AutoDetect = true
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}
	entry := alpha.language()
	entry.Spec.DetectPackages = func(ctx context.Context, _ string) ([]string, error) {
		<-ctx.Done()
		return []string{"partial.prefix"}, ctx.Err()
	}

	got, err := Run(t.Context(), Request{Root: root, Config: cfg, Languages: []Language{entry}})

	require.ErrorIs(t, err, ErrTimeout)
	assert.True(t, got.Partial)
	assert.Empty(t, alpha.instances(), "the deadline expires before analyzer construction")
}

func TestRunReturnsAPartialResultWhenTheTimeoutElapses(t *testing.T) {
	root := writeTree(t, map[string]string{
		"a.alpha": "a", "b.alpha": "b", "c.alpha": "c", "d.alpha": "d",
	})
	cfg := testConfig(langAlpha)
	cfg.Timeout = 30 * time.Millisecond
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", block: true}

	got, err := run(t, root, cfg, alpha)

	require.Error(t, err)
	require.ErrorIs(t, err, ErrTimeout)
	assert.Contains(t, err.Error(), "timeout of 30ms elapsed")
	assert.True(t, got.Partial)
	assert.False(t, got.Blocked)
	assert.Empty(t, got.Files, "every analyzer was still waiting")
	require.Len(t, got.Warnings, 1)
	assert.Equal(t, "timeout of 30ms elapsed; 0 files analyzed, 4 skipped", got.Warnings[0])
	assert.Equal(t, int64(len(alpha.instances())), alpha.closes.Load(), "the workers still release their analyzers")
}

func TestRunIsPartialWhenAFileRanOutOfTimeBeforeTheDeadline(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a"})
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", err: fmt.Errorf("parse: %w", context.DeadlineExceeded)}

	got, err := run(t, root, testConfig(langAlpha), alpha)

	require.ErrorIs(t, err, ErrTimeout, "the parser's clock ran out first; the run still ran out of time")
	assert.True(t, got.Partial)
	assert.Equal(t, "timeout of 1m0s elapsed; 0 files analyzed, 1 skipped", got.Warnings[0])
}

func TestFirstRoundQueuesTheFilesInScopeFirst(t *testing.T) {
	f := found{
		all:      []candidate{{path: "a.alpha", lang: langAlpha}, {path: "z.alpha", lang: langAlpha}},
		scope:    map[string]bool{"z.alpha": true},
		narrowed: true,
	}

	jobs := firstRound(f, map[config.Language]bool{langAlpha: true})

	require.Len(t, jobs, 2)
	assert.Equal(t, collectJob{candidate: candidate{path: "z.alpha", lang: langAlpha}, full: true}, jobs[0])
	assert.False(t, jobs[1].full)
}

func TestRunPreservesFinalizedBlockingOutcomeWhenCancellationReturnsAPartialResult(t *testing.T) {
	// One worker, so a.alpha is reported before b.alpha blocks the run;
	// with two, the worker holding a.alpha can see the cancellation first
	// and drop it as a remaining file.
	previous := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	cfg := testConfig(langAlpha)
	cfg.Timeout = time.Second
	blockStarted := make(chan struct{}, 1)
	alpha := &fakeLanguage{
		id:           langAlpha,
		ext:          ".alpha",
		result:       oneUnit("A", map[config.ItemID]int{config.ItemConditionalBranch: 11}),
		block:        true,
		blockPath:    "b.alpha",
		blockStarted: blockStarted,
	}

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() {
		select {
		case <-blockStarted:
			cancel()
		case <-ctx.Done():
		}
	}()

	got, err := Run(ctx, Request{Root: root, Config: cfg, Languages: []Language{alpha.language()}})

	require.ErrorIs(t, err, ErrTimeout)
	assert.True(t, got.Partial)
	assert.True(t, got.Blocked, "partial results must retain the finalized blocking outcome")
	assert.Equal(t, []string{"a.alpha"}, paths(got.Files))
}

func TestRunStopsResolvingWhenTheDeadlinePassesDuringResolve(t *testing.T) {
	// One worker, so the files are resolved in path order and the deadline
	// passes while a.alpha is resolved.
	previous := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b", "c.alpha": "c"})
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	t.Cleanup(cancel)
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil), onResolve: func(path string) {
		if path == "a.alpha" {
			<-ctx.Done()
		}
	}}

	got, err := Run(ctx, Request{Root: root, Config: testConfig(langAlpha), Languages: []Language{alpha.language()}})

	require.ErrorIs(t, err, ErrTimeout)
	assert.True(t, got.Partial)
	assert.Equal(t, []string{"a.alpha"}, paths(got.Files), "the file resolved in time is reported")
	require.Len(t, got.Warnings, 1)
	assert.Contains(t, got.Warnings[0], "1 files analyzed, 2 skipped")
	assert.Len(t, alpha.contexts, 1, "Resolve is not called after the deadline")
}

func TestRunReturnsAPartialResultWhenTheCallerCancels(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	cfg := testConfig(langAlpha)
	cfg.Timeout = 0
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", block: true}

	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		for len(alpha.instances()) == 0 {
			time.Sleep(time.Millisecond)
		}
		cancel()
	}()
	got, err := Run(ctx, Request{Root: root, Config: cfg, Languages: []Language{alpha.language()}})

	require.ErrorIs(t, err, ErrTimeout)
	assert.True(t, got.Partial)
	require.Len(t, got.Warnings, 1)
	assert.Contains(t, got.Warnings[0], "run canceled;")
}

func TestRunWithoutATimeoutAnalyzesEverything(t *testing.T) {
	root := writeTree(t, map[string]string{"a.alpha": "a", "b.alpha": "b"})
	cfg := testConfig(langAlpha)
	cfg.Timeout = 0
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", result: oneUnit("A", nil)}

	got, err := run(t, root, cfg, alpha)

	require.NoError(t, err)
	assert.Len(t, got.Files, 2)
}
