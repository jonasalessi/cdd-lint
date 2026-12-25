package kotlin

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// analyzer reads Kotlin files one at a time. It owns one tree-sitter parser
// and one reusable cursor, neither of which is safe for concurrent use, so
// the pipeline builds one analyzer per worker and closes it when the worker
// exits.
type analyzer struct {
	platform jvm.Platform
	grammar  *grammar
	parser   *ts.Parser
	cursor   *ts.TreeCursor
}

// NewAnalyzer returns a Kotlin analyzer. The returned value holds native
// resources and implements io.Closer; the pipeline must close it.
func NewAnalyzer(opts analyze.Options) analyze.Analyzer {
	return &analyzer{
		platform: jvm.Platform{Prefixes: opts.InternalPrefixes, IsStdlib: isStdlib, Defaults: defaultTypes()},
		grammar:  sharedGrammar(),
		parser:   ts.NewParser(),
	}
}

// Close releases the parser and cursor. The tree-sitter binding installs no
// finalizers, so anything not closed leaks on the C heap. Close is
// idempotent.
func (a *analyzer) Close() error {
	if a.cursor != nil {
		a.cursor.Close()
		a.cursor = nil
	}
	if a.parser != nil {
		a.parser.Close()
		a.parser = nil
	}
	return nil
}

// Collect parses one file and reads its declarations and, on a full pass,
// everything Resolve needs. A file that does not parse has one warning and
// nothing else. Only `.kt` is accepted.
func (a *analyzer) Collect(ctx context.Context, in analyze.CollectInput) (analyze.Facts, error) {
	if ext := path.Ext(in.Path); !strings.EqualFold(ext, extKotlin) {
		return analyze.Facts{}, fmt.Errorf("%s: unsupported Kotlin extension %q", in.Path, ext)
	}
	tree, src, err := a.parseFile(ctx, in.Src)
	if err != nil {
		return analyze.Facts{}, fmt.Errorf("%s: %w", in.Path, err)
	}
	defer tree.Close()
	in.Src = src
	root := tree.RootNode()
	if root.HasError() {
		return analyze.Facts{Path: in.Path, Warnings: []string{treesitter.SyntaxWarning(root)}}, nil
	}
	return a.facts(ctx, root, in)
}

// facts reads the declarations of the file and, on a full pass, its
// segments. Once ctx ends, facts returns its error and no facts.
func (a *analyzer) facts(ctx context.Context, root *ts.Node, in analyze.CollectInput) (analyze.Facts, error) {
	r := newReader(ctx, a.grammar, in, a.treeCursor(root))
	r.read(root)
	if err := ctx.Err(); err != nil {
		return analyze.Facts{}, fmt.Errorf("%s: %w", in.Path, err)
	}
	facts := analyze.Facts{Path: in.Path, Declarations: r.declarations}
	if in.Full {
		facts.Private = r.file
	}
	return facts, nil
}

// Resolve turns the facts of one file into units.
func (a *analyzer) Resolve(
	ctx context.Context, facts analyze.Facts, rc analyze.ResolveContext,
) (analyze.FileResult, error) {
	return jvm.Resolve(ctx, facts, rc, a.platform)
}

// parseFile parses src and, when the grammar rejects it, patched copies of
// it within one shared parse budget. It returns the tree to read and the
// source that tree was parsed from: a patched copy only when its parse has
// no error.
func (a *analyzer) parseFile(ctx context.Context, src []byte) (*ts.Tree, []byte, error) {
	return a.parseFileWith(ctx, src, a.parse)
}

func (a *analyzer) parseFileWith(
	ctx context.Context,
	src []byte,
	run func(context.Context, []byte, *ts.Tree) (*ts.Tree, error),
) (*ts.Tree, []byte, error) {
	fileBudget := treesitter.Budget(ctx)
	fileCtx, cancel := context.WithTimeout(ctx, fileBudget)
	defer cancel()
	tree, err := run(fileCtx, src, nil)
	if err != nil {
		return nil, nil, fileParseError(ctx, fileBudget, err)
	}
	if !tree.RootNode().HasError() {
		return tree, src, nil
	}
	parse := func(patched []byte, old *ts.Tree) (*ts.Tree, error) { return run(fileCtx, patched, old) }
	retried, patched, err := reparsePatched(a.grammar, tree, src, parse)
	if err != nil {
		tree.Close()
		return nil, nil, fileParseError(ctx, fileBudget, err)
	}
	if retried != nil {
		tree.Close()
		return retried, patched, nil
	}
	return tree, src, nil
}

// fileParseError translates an error from the per-file timeout context so a
// file that exhausts its own ParseBudget stays a file error rather than
// signaling a run-wide DeadlineExceeded.
func fileParseError(ctx context.Context, fileBudget time.Duration, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if fileBudget < treesitter.ParseBudget {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("parsing did not finish within %s", treesitter.ParseBudget)
	}
	return err
}

// parse binds the grammar on first use and runs the parser over src within
// the shared parse budget, reusing old when non-nil.
func (a *analyzer) parse(ctx context.Context, src []byte, old *ts.Tree) (*ts.Tree, error) {
	if a.parser == nil {
		return nil, fmt.Errorf("analyzer is closed")
	}
	if a.parser.Language() == nil {
		if err := a.parser.SetLanguage(a.grammar.lang); err != nil {
			return nil, fmt.Errorf("set grammar: %w", err)
		}
	}
	return treesitter.Reparse(ctx, a.parser, src, old)
}

// treeCursor returns the analyzer's cursor, creating it on first use. A
// cursor is not bound to the tree it was created from: the walk resets it
// onto whichever node it is given.
func (a *analyzer) treeCursor(n *ts.Node) *ts.TreeCursor {
	if a.cursor == nil {
		a.cursor = n.Walk()
	}
	return a.cursor
}
