package typescript

import (
	"context"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// collector walks the statements of one file and records, per statement,
// the occurrences it can count alone and the module-level names Resolve
// must classify. It only dispatches: each node goes to the rules that react
// to its kind. It is rebuilt for every file.
type collector struct {
	g      *grammar
	ctx    context.Context
	cursor *ts.TreeCursor
	ledger *ledger
	// place is where the walk stands; the rules read it.
	place *place
	// scopes and skip are shared by the rules and reset for every
	// statement: local scopes never cross a top-level statement.
	scopes           *localScopes
	skip             map[uintptr]bool
	branches         *branches
	loops            *loops
	operators        *operators
	locals           *locals
	references       *references
	inheritance      *inheritance
	arguments        *arguments
	pendingArguments *pendingArguments
	handlers         [kindCount][]handler
}

// handler reacts to one node kind; the walk always descends, because a
// unit owns every construct nested inside it.
type handler func(n *ts.Node)

// collectFile walks every code statement of top into its segment. Once ctx
// ends, the statements left are not walked.
func collectFile(ctx context.Context, g *grammar, top *topLevel, cursor *ts.TreeCursor) *fileFacts {
	c := newCollector(ctx, g, top, cursor)
	facts := &fileFacts{path: top.path, module: top.module}
	for i := range top.statements {
		facts.segments = append(facts.segments, c.collect(&top.statements[i]))
	}
	facts.sightings, facts.doubts = c.ledger.sightings, c.ledger.doubts
	return facts
}

// newCollector builds the rules of one file around one ledger and one set
// of local scopes.
func newCollector(ctx context.Context, g *grammar, top *topLevel, cursor *ts.TreeCursor) *collector {
	l, scopes, skip := &ledger{path: top.path}, newLocalScopes(), map[uintptr]bool{}
	at := &place{scopes: scopes}
	refs := &references{g: g, src: top.src, module: top.module, scopes: scopes, place: at, skip: skip, ledger: l}
	pending := &pendingArguments{module: top.module, scopes: scopes, place: at, ledger: l}
	c := &collector{
		g:          g,
		ctx:        ctx,
		cursor:     cursor,
		ledger:     l,
		place:      at,
		scopes:     scopes,
		skip:       skip,
		branches:   &branches{g: g, place: at, ledger: l},
		loops:      &loops{place: at, ledger: l},
		operators:  &operators{ledger: l},
		locals:     &locals{g: g, src: top.src, scopes: scopes, place: at, skip: skip, ledger: l},
		references: refs,
		inheritance: &inheritance{
			g:      g,
			src:    top.src,
			module: top.module,
			refs:   refs,
			scopes: scopes,
			place:  at,
			ledger: l,
		},
		arguments:        &arguments{g: g, src: top.src, pending: pending, ledger: l},
		pendingArguments: pending,
	}
	c.handlers = c.handlersByKind()
	return c
}

// collect walks one statement and settles the names it mentions.
func (c *collector) collect(st *statement) segment {
	seg := segment{owner: st.owner, line: st.line, col: st.col}
	c.ledger.open(&seg)
	c.scopes.reset()
	clear(c.skip)
	treesitter.Walk(c.ctx, c.cursor, &st.node, c.visit)
	c.references.settle()
	c.pendingArguments.settle()
	c.inheritance.settle()
	return seg
}

// visit is the walk callback; it always descends.
func (c *collector) visit(n *ts.Node, up treesitter.Path[frame]) (frame, bool) {
	k := c.g.kindOf(n)
	c.place.enter(n, k, up)
	for _, h := range c.handlers[k] {
		h(n)
	}
	return c.place.here, true
}

// field returns the child of n in the field with the given id.
func field(n *ts.Node, id uint16) *ts.Node {
	return n.ChildByFieldId(id)
}
