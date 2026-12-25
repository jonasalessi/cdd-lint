package analyze

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// The pipeline is language-agnostic, so its tests run against synthetic
// languages: a real id here would tie the package to the registry.
const (
	langAlpha config.Language = "alpha"
	langBeta  config.Language = "beta"
)

// kindClass is the unit kind the fixtures report.
const kindClass = "class"

// fakeAnalyzer returns canned facts and results and records what it saw,
// so a test can prove which files reached which analyzer and how.
type fakeAnalyzer struct {
	lang     *fakeLanguage
	opts     Options
	resolved bool
}

// Collect records the path and returns the canned facts of the path.
func (a *fakeAnalyzer) Collect(ctx context.Context, in CollectInput) (Facts, error) {
	f := a.lang
	f.record(in)
	if f.block && (f.blockPath == "" || f.blockPath == in.Path) {
		if f.blockStarted != nil {
			f.blockStarted <- struct{}{}
		}
		<-ctx.Done()
		return Facts{}, ctx.Err()
	}
	if err := f.errorOf(in); err != nil {
		return Facts{}, err
	}
	facts := f.facts[in.Path]
	facts.Private = in.Path
	return facts, nil
}

// Resolve returns the canned result of the path the facts came from.
func (a *fakeAnalyzer) Resolve(ctx context.Context, facts Facts, rc ResolveContext) (FileResult, error) {
	f := a.lang
	a.resolved = true
	f.mu.Lock()
	f.contexts = append(f.contexts, rc)
	f.mu.Unlock()
	path, ok := facts.Private.(string)
	if !ok {
		return FileResult{}, nil
	}
	if f.onResolve != nil {
		f.onResolve(ctx, path)
	}
	if err := ctx.Err(); err != nil && f.honorsContext {
		return FileResult{}, err
	}
	if r, ok := f.results[path]; ok {
		return r, nil
	}
	return f.result, nil
}

// Close counts the release, so a leaked analyzer shows up as a missing one.
func (a *fakeAnalyzer) Close() error {
	a.lang.closes.Add(1)
	if a.resolved {
		return a.lang.resolveCloseErr
	}
	return nil
}

// fakeLanguage is one synthetic language: the spec the walk needs and the
// factory that hands every worker its own analyzer.
type fakeLanguage struct {
	id     config.Language
	ext    string
	spec   config.LanguageSpec
	result FileResult
	// results and facts override result and the empty facts per path.
	results map[string]FileResult
	facts   map[string]Facts
	err     error
	// errs overrides err per path.
	errs map[string]error
	// fullErrs fails only the full Collect of a path, so its declarations
	// still reach the table.
	fullErrs map[string]error
	// resolveCloseErr is what Close returns once the analyzer resolved a
	// file.
	resolveCloseErr error
	block           bool
	// blockPath limits blocking to one path when set; otherwise every
	// analyzed path blocks.
	blockPath    string
	blockStarted chan<- struct{}
	// onResolve runs at the start of every Resolve with its context and the
	// path.
	onResolve func(ctx context.Context, path string)
	// honorsContext makes Resolve return the error of its context once the
	// context is done, the way a real analyzer does.
	honorsContext bool

	closes   atomic.Int64
	mu       sync.Mutex
	built    []*fakeAnalyzer
	inputs   []CollectInput
	contexts []ResolveContext
}

// language is the registry entry the request carries.
func (f *fakeLanguage) language() Language {
	spec := f.spec
	spec.ID, spec.Extensions = f.id, []string{f.ext}
	return Language{Spec: spec, NewAnalyzer: f.newAnalyzer}
}

// newAnalyzer builds one analyzer and keeps it, together with the Options
// the pipeline passed in.
func (f *fakeLanguage) newAnalyzer(opts Options) Analyzer {
	a := &fakeAnalyzer{lang: f, opts: opts}
	f.mu.Lock()
	f.built = append(f.built, a)
	f.mu.Unlock()
	return a
}

// errorOf is the error Collect returns for in, if any.
func (f *fakeLanguage) errorOf(in CollectInput) error {
	if err, ok := f.fullErrs[in.Path]; ok && in.Full {
		return err
	}
	if err, ok := f.errs[in.Path]; ok {
		return err
	}
	return f.err
}

func (f *fakeLanguage) record(in CollectInput) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs = append(f.inputs, CollectInput{Path: in.Path, Full: in.Full})
}

// instances returns every analyzer built so far.
func (f *fakeLanguage) instances() []*fakeAnalyzer {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*fakeAnalyzer(nil), f.built...)
}

// paths returns every path this language collected, sorted, once each.
func (f *fakeLanguage) paths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, in := range f.inputs {
		out = append(out, in.Path)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// fullPaths returns the paths collected with Full set, sorted.
func (f *fakeLanguage) fullPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, in := range f.inputs {
		if in.Full {
			out = append(out, in.Path)
		}
	}
	slices.Sort(out)
	return out
}

// oneUnit is the result of an analyzer that reports a single unit with the
// given counts, one occurrence per item.
func oneUnit(name string, counts map[config.ItemID]int) FileResult {
	return FileResult{Units: []Unit{unitWith(name, counts)}}
}

// unitWith is a class unit with one occurrence per item in counts.
func unitWith(name string, counts map[config.ItemID]int) Unit {
	u := Unit{Name: name, Kind: kindClass, Line: 1, Col: 1}
	for _, id := range config.Items() {
		if n, ok := counts[id]; ok {
			u.Occurrences = append(u.Occurrences, Occurrence{Item: id, Line: 2, Col: 1, Count: n})
		}
	}
	return u
}

// writeTree lays out files under a fresh directory and returns its path.
// The keys are slash-separated paths, the values the file contents.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	}
	return root
}

// testConfig is a minimal valid configuration for the synthetic languages:
// three items and one limit per language, all under config.PatternAll.
func testConfig(langs ...config.Language) *config.Config {
	cfg := &config.Config{
		Version:     config.SchemaVersion,
		ProjectType: config.ProjectGreenfield,
		Units:       make(map[config.Language]config.UnitMode, len(langs)),
		Items:       make(map[config.Language]config.PatternItems, len(langs)),
		ICPLimits:   make(map[config.Language]config.PatternLimits, len(langs)),
		Enforcement: config.Enforcement{BlockOnCI: true, LegacyMode: config.ModeStrictAll},
		Timeout:     time.Minute,
		Reporter:    config.Reporter{Format: config.FormatConsole},
	}
	for _, lang := range langs {
		cfg.Units[lang] = config.UnitType
		cfg.Items[lang] = config.PatternItems{{
			Pattern: config.PatternAll,
			Items: map[config.ItemID]config.ItemSetting{
				config.ItemConditionalBranch: points(1),
				config.ItemLogicalOperator:   points(1),
				config.ItemFrameworkCoupling: points(2),
			},
		}}
		cfg.ICPLimits[lang] = config.PatternLimits{{Pattern: config.PatternAll, Limit: 10}}
	}
	return cfg
}

// points is an item setting for both sides.
func points(n int) config.ItemSetting {
	return config.ItemSetting{Points: n, AppliesTo: config.SideBoth}
}

// paths returns the path of every report, in order.
func paths(files []FileReport) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}
