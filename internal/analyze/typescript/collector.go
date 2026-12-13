package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
)

// collector walks the statements of one file and records, per statement,
// the occurrences it can count alone and the module-level names Resolve
// must classify. It only dispatches: each node goes to the rules that react
// to its kind. It is rebuilt for every file.
type collector struct {
	g      *grammar
	cursor *ts.TreeCursor
	ledger *ledger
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

// collectFile walks every code statement of top into its segment.
func collectFile(g *grammar, top *topLevel, cursor *ts.TreeCursor) *fileFacts {
	c := newCollector(g, top, cursor)
	facts := &fileFacts{path: top.path, module: top.module}
	for i := range top.statements {
		facts.segments = append(facts.segments, c.collect(&top.statements[i]))
	}
	facts.sightings, facts.doubts = c.ledger.sightings, c.ledger.doubts
	return facts
}

// newCollector builds the rules of one file around one ledger and one set
// of local scopes.
func newCollector(g *grammar, top *topLevel, cursor *ts.TreeCursor) *collector {
	l, scopes, skip := &ledger{path: top.path}, newLocalScopes(), map[uintptr]bool{}
	refs := &references{g: g, src: top.src, module: top.module, scopes: scopes, skip: skip, ledger: l}
	pending := &pendingArguments{module: top.module, scopes: scopes, ledger: l}
	c := &collector{
		g: g, cursor: cursor, ledger: l, scopes: scopes, skip: skip,
		branches:         &branches{g: g, ledger: l},
		loops:            &loops{g: g, ledger: l},
		operators:        &operators{ledger: l},
		locals:           &locals{g: g, src: top.src, scopes: scopes, skip: skip, ledger: l},
		references:       refs,
		inheritance:      &inheritance{g: g, src: top.src, module: top.module, refs: refs, scopes: scopes, ledger: l},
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
	treesitter.Walk(c.cursor, &st.node, c.visit)
	c.references.settle()
	c.pendingArguments.settle()
	c.inheritance.settle()
	return seg
}

// visit is the walk callback.
func (c *collector) visit(n *ts.Node) bool {
	for _, h := range c.handlers[c.g.kindOf(n)] {
		h(n)
	}
	return true
}

// field returns the child of n in the field with the given id.
func field(n *ts.Node, id uint16) *ts.Node {
	return n.ChildByFieldId(id)
}
