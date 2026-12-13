package typescript

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// loops counts each loop, and each loop nested in another loop of the same
// function once more.
type loops struct {
	g      *grammar
	ledger *ledger
}

// loop counts a loop, and one more when it sits inside another loop of the
// same function.
func (l *loops) loop(n *ts.Node) {
	l.ledger.count(config.ItemLoop, config.ConstructLoop, keyword(n))
	if l.insideLoop(n) {
		l.ledger.count(config.ItemNestedLoop, config.ConstructNestedLoop, keyword(n))
	}
}

// insideLoop reports whether a loop encloses n before a function boundary
// does: a loop in a lambda inside a loop is not nested.
func (l *loops) insideLoop(n *ts.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch l.g.kindOf(p) {
		case kindForStatement, kindForInStatement, kindWhileStatement, kindDoStatement:
			return true
		case kindArrowFunction, kindFunctionExpression, kindGeneratorFunction, kindFunctionDeclaration,
			kindGeneratorFunctionDeclaration, kindMethodDefinition:
			return false
		}
	}
	return false
}
