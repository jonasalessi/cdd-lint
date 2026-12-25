package typescript

import (
	"context"
	"fmt"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// analyzer reads TypeScript files in the two steps of analyze.Analyzer. It
// owns one tree-sitter parser and one reusable cursor, neither of which is
// safe for concurrent use, so the pipeline builds one analyzer per worker
// and closes it when the worker exits.
type analyzer struct {
	config   tsconfig
	prefixes internalPrefixes
	grammars *grammars
	parser   *ts.Parser
	cursor   *ts.TreeCursor
	// current is the grammar the parser is set to, so switching languages
	// between files costs nothing when the extension does not change.
	current *grammar
}

// NewAnalyzer returns a TypeScript analyzer for the project at opts.Root,
// which reads the tsconfig.json there. The returned value holds native
// resources and implements io.Closer; the pipeline must close it.
func NewAnalyzer(opts analyze.Options) analyze.Analyzer {
	return newAnalyzer(projectConfig(opts.Root), opts)
}

// NewRun reads the tsconfig.json at opts.Root once and returns the
// constructor of the analyzers of one run, which share it.
func NewRun(opts analyze.Options) func(analyze.Options) analyze.Analyzer {
	cfg := projectConfig(opts.Root)
	return func(opts analyze.Options) analyze.Analyzer { return newAnalyzer(cfg, opts) }
}

// projectConfig is the tsconfig.json at root; an unreadable one maps no
// aliases.
func projectConfig(root string) tsconfig {
	cfg, err := readTSConfig(root)
	if err != nil {
		return tsconfig{}
	}
	return cfg
}

// newAnalyzer returns an analyzer that maps specifiers with cfg.
func newAnalyzer(cfg tsconfig, opts analyze.Options) *analyzer {
	return &analyzer{
		config:   cfg,
		prefixes: newInternalPrefixes(opts.InternalPrefixes),
		grammars: sharedGrammars(),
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

// Collect parses one file and returns its declarations; a full Collect also
// keeps what Resolve needs. A file that does not parse has one warning
// naming the position of the first syntax error, and no declarations. Once
// ctx ends, Collect returns its error and no facts.
func (a *analyzer) Collect(ctx context.Context, in analyze.CollectInput) (analyze.Facts, error) {
	g, err := a.grammars.forPath(in.Path)
	if err != nil {
		return analyze.Facts{}, err
	}
	tree, err := parseFile(ctx, g, in.Src, a.parse)
	if err != nil {
		return analyze.Facts{}, fmt.Errorf("%s: %w", in.Path, err)
	}
	defer tree.Close()
	facts := a.collectTree(ctx, g, tree.RootNode(), in)
	if err := ctx.Err(); err != nil {
		return analyze.Facts{}, fmt.Errorf("%s: %w", in.Path, err)
	}
	return facts, nil
}

// collectTree reads the facts of a parsed file, walking its statements
// until ctx ends.
func (a *analyzer) collectTree(ctx context.Context, g *grammar, root *ts.Node, in analyze.CollectInput) analyze.Facts {
	facts := analyze.Facts{Path: in.Path}
	if root.HasError() {
		facts.Warnings = []string{treesitter.SyntaxWarning(root)}
		return facts
	}
	top := readTopLevel(g, root, in.Src, in.Path)
	facts.Declarations = top.decls.entries
	if in.Full {
		facts.Private = collectFile(ctx, g, top, a.treeCursor(root))
	}
	return facts
}

// Resolve turns a fully collected file into units with the project table.
// A file that did not parse has no units. Once ctx ends, Resolve returns
// its error and no result.
func (a *analyzer) Resolve(
	ctx context.Context, facts analyze.Facts, rc analyze.ResolveContext,
) (analyze.FileResult, error) {
	ff, ok := facts.Private.(*fileFacts)
	if !ok {
		return analyze.FileResult{}, nil
	}
	modules := &moduleResolver{ctx: ctx, table: rc.Table, config: a.config, prefixes: a.prefixes}
	exports := newExportResolver(ctx, rc.Table, modules)
	result := newFileResolver(ff, rc.Mode, exports).resolve()
	if err := ctx.Err(); err != nil {
		return analyze.FileResult{}, err
	}
	return result, nil
}

// parse sets the parser to g when the previous file used another grammar
// and runs it over src within the shared parse budget.
func (a *analyzer) parse(ctx context.Context, g *grammar, src []byte) (*ts.Tree, error) {
	if a.parser == nil {
		return nil, fmt.Errorf("analyzer is closed")
	}
	if a.current != g {
		if err := a.parser.SetLanguage(g.lang); err != nil {
			return nil, fmt.Errorf("set grammar: %w", err)
		}
		a.current = g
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
