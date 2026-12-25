package golang

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
)

// analyzer reads Go files in the two steps of analyze.Analyzer. It parses
// with go/parser, so it owns no native resource and does not implement
// io.Closer; every Collect builds its own token.FileSet.
type analyzer struct {
	modules  *moduleIndex
	prefixes []string
}

// NewAnalyzer returns a Go analyzer for the project at opts.Root. The
// internal prefixes are the import paths the configuration counts as
// internal, on top of the module of each file.
func NewAnalyzer(opts analyze.Options) analyze.Analyzer {
	return &analyzer{modules: newModuleIndex(opts.Root), prefixes: opts.InternalPrefixes}
}

// Collect parses one file and returns its declarations and receiver types.
// A full Collect also keeps the parsed file for Resolve. An empty file has no
// facts, and a file that does not parse has one warning and no declarations.
func (a *analyzer) Collect(ctx context.Context, in analyze.CollectInput) (analyze.Facts, error) {
	if err := checkInput(ctx, in.Path); err != nil {
		return analyze.Facts{}, err
	}
	facts := analyze.Facts{Path: in.Path}
	if len(bytes.TrimSpace(in.Src)) == 0 {
		return facts, nil
	}
	return a.collectParsed(in, facts), nil
}

// collectParsed fills facts from the parsed file.
func (a *analyzer) collectParsed(in analyze.CollectInput, facts analyze.Facts) analyze.Facts {
	src, err := parseSource(in)
	if err != nil {
		facts.Warnings = []string{syntaxWarning(err)}
		return facts
	}
	src.scope = a.modules.scope(in.Path, src.file.Name.Name)
	src.internal = internalPaths{module: a.modules.modulePath(in.Path), prefixes: a.prefixes}
	facts.Declarations = declarationsOf(src)
	facts.MemberOwners = memberOwners(src)
	if in.Full {
		facts.Private = src
	}
	return facts
}

// Resolve turns a fully collected file into units. A generated file and a
// file that did not parse have no units. Once ctx ends, Resolve returns its
// error and no result.
func (a *analyzer) Resolve(
	ctx context.Context, facts analyze.Facts, rc analyze.ResolveContext,
) (analyze.FileResult, error) {
	src, ok := facts.Private.(*source)
	if !ok || src.generated {
		return analyze.FileResult{}, nil
	}
	result := newFileResolver(ctx, src, facts.Path, rc).resolve()
	if err := ctx.Err(); err != nil {
		return analyze.FileResult{}, err
	}
	return result, nil
}

// SkipOversized reports whether the leading bytes of an oversized Go file
// carry the standard generated-file header before its package clause.
func (a *analyzer) SkipOversized(path string, head []byte) bool {
	return isGeneratedHeader(path, head)
}

// checkInput rejects a file that is not `.go` and a canceled run.
func checkInput(ctx context.Context, p string) error {
	if ext := path.Ext(p); !strings.EqualFold(ext, extGo) {
		return fmt.Errorf("%s: unsupported Go extension %q", p, ext)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	return nil
}
