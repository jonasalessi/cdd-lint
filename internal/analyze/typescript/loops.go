package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loops counts each loop, and each loop nested in another loop of the same
// function once more.
type loops struct {
	g      *grammar
	ledger *ledger
}

// nesting is how a loop sits among the loops that enclose it.
type nesting uint8

const (
	notNested nesting = iota
	// nestedInFunction is a loop inside another loop of the same function.
	nestedInFunction
	// nestedAcrossFunction is a loop in a function that a loop encloses.
	nestedAcrossFunction
)

// loop counts a loop, and one more when it sits inside another loop of the
// same function. A loop in a function that a loop encloses is a doubt.
func (l *loops) loop(n *ts.Node) {
	at := keyword(n)
	l.ledger.count(config.ItemLoop, config.ConstructLoop, at)
	switch l.nestingOf(n) {
	case nestedInFunction:
		l.ledger.count(config.ItemNestedLoop, config.ConstructNestedLoop, at)
	case nestedAcrossFunction:
		l.ledger.doubt(loopAcrossFunction, treesitter.SpanOf(at))
	}
}

// nestingOf finds the innermost loop that encloses n and tells whether a
// function boundary lies between them.
func (l *loops) nestingOf(n *ts.Node) nesting {
	crossed := false
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch {
		case l.isLoop(p) && crossed:
			return nestedAcrossFunction
		case l.isLoop(p):
			return nestedInFunction
		case l.isFunction(p):
			crossed = true
		}
	}
	return notNested
}

// isLoop reports whether n is a loop statement.
func (l *loops) isLoop(n *ts.Node) bool {
	switch l.g.kindOf(n) {
	case kindForStatement, kindForInStatement, kindWhileStatement, kindDoStatement:
		return true
	default:
		return false
	}
}

// isFunction reports whether n starts a function of its own.
func (l *loops) isFunction(n *ts.Node) bool {
	switch l.g.kindOf(n) {
	case kindArrowFunction, kindFunctionExpression, kindGeneratorFunction, kindFunctionDeclaration,
		kindGeneratorFunctionDeclaration, kindMethodDefinition:
		return true
	default:
		return false
	}
}
