package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/treesitter"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loops counts each loop, and each loop nested in another loop of the same
// function once more.
type loops struct {
	place  *place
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
	switch l.place.parent().loops {
	case nestedInFunction:
		l.ledger.count(config.ItemNestedLoop, config.ConstructNestedLoop, at)
	case nestedAcrossFunction:
		l.ledger.doubt(loopAcrossFunction, treesitter.SpanOf(at))
	}
}

// loopsInside returns how a loop written directly inside a node of kind k
// nests, given outer, how a loop written beside that node nests. The
// innermost loop that encloses a loop counts, and a function boundary
// between them makes it a doubt.
func loopsInside(k kind, outer nesting) nesting {
	switch {
	case isLoop(k):
		return nestedInFunction
	case isFunction(k) && outer != notNested:
		return nestedAcrossFunction
	default:
		return outer
	}
}

// isLoop reports whether a node of kind k is a loop statement.
func isLoop(k kind) bool {
	switch k {
	case kindForStatement, kindForInStatement, kindWhileStatement, kindDoStatement:
		return true
	default:
		return false
	}
}

// isFunction reports whether a node of kind k starts a function of its own.
func isFunction(k kind) bool {
	switch k {
	case kindArrowFunction, kindFunctionExpression, kindGeneratorFunction, kindFunctionDeclaration,
		kindGeneratorFunctionDeclaration, kindMethodDefinition:
		return true
	default:
		return false
	}
}
