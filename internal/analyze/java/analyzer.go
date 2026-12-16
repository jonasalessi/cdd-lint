package java

import (
	"context"
	"fmt"
	"path"
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// analyzer reads Java files one at a time. It owns one tree-sitter parser
// and one reusable cursor, neither of which is safe for concurrent use, so
// the pipeline builds one analyzer per worker and closes it when the worker
// exits.
type analyzer struct {
	platform jvm.Platform
	grammar  *grammar
	parser   *ts.Parser
	cursor   *ts.TreeCursor
}

// NewAnalyzer returns a Java analyzer. The returned value holds native
// resources and implements io.Closer; the pipeline must close it.
func NewAnalyzer(opts analyze.Options) analyze.Analyzer {
	return &analyzer{
		platform: jvm.Platform{Prefixes: opts.InternalPrefixes, IsStdlib: jvm.IsJDK, Defaults: jvm.JavaLangDefaults()},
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
// nothing else. Only `.java` is accepted.
func (a *analyzer) Collect(ctx context.Context, in analyze.CollectInput) (analyze.Facts, error) {
	if ext := path.Ext(in.Path); !strings.EqualFold(ext, extJava) {
		return analyze.Facts{}, fmt.Errorf("%s: unsupported Java extension %q", in.Path, ext)
	}
	tree, err := a.parse(ctx, in.Src)
	if err != nil {
		return analyze.Facts{}, fmt.Errorf("%s: %w", in.Path, err)
	}
	defer tree.Close()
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

// parse binds the grammar on first use and runs the parser over src within
// the shared parse budget.
func (a *analyzer) parse(ctx context.Context, src []byte) (*ts.Tree, error) {
	if a.parser == nil {
		return nil, fmt.Errorf("analyzer is closed")
	}
	if a.parser.Language() == nil {
		if err := a.parser.SetLanguage(a.grammar.lang); err != nil {
			return nil, fmt.Errorf("set grammar: %w", err)
		}
	}
	return treesitter.Parse(ctx, a.parser, src)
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
