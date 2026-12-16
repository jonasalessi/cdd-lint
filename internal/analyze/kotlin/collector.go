package kotlin

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
)

// rule reads one node kind into the segment being collected.
type rule func(c *collector, n *ts.Node)

// rules maps each node kind to the rule that reads it. A kind with no rule
// adds nothing, and the walk still descends into it, because a unit owns
// every construct nested inside it.
var rules = [kindCount]rule{
	kindIfExpression:         ifExpression,
	kindWhenEntry:            whenEntry,
	kindForStatement:         forLoop,
	kindWhileStatement:       loop,
	kindDoWhileStatement:     loop,
	kindBinaryExpression:     binaryOperator,
	kindNavigationExpression: navigation,
	kindTryExpression:        tryBlock,
	kindCatchBlock:           catchBlock,
	kindFinallyBlock:         finallyBlock,
	kindThrowExpression:      throwKeyword,
	kindCallExpression:       call,
	kindValueArgument:        valueArgument,
	kindUserType:             typeName,
	kindDelegationSpecifier:  supertype,
	kindObjectLiteral:        anonymousObject,
	kindClassDeclaration:     localType,
	kindObjectDeclaration:    localType,
	kindCompanionObject:      localType,
	kindTypeParameter:        typeParameter,
	kindVariableDeclaration:  boundVariable,
	kindParameter:            boundVariable,
	kindPropertyDeclaration:  property,
	kindClassParameter:       classParameter,
}

// collector reads the subtree of one segment.
type collector struct {
	jvm.Recorder
	g     *grammar
	chain jvm.Chain
	// up holds the ancestors of the node being visited.
	up ancestors
}

// newCollector returns a collector filling seg, whose sightings go to file.
func newCollector(g *grammar, in analyze.CollectInput, file *jvm.File, seg *jvm.Segment) *collector {
	return &collector{Recorder: jvm.Recorder{Src: in.Src, Path: in.Path, File: file, Seg: seg}, g: g}
}

// visit is the walk callback; it always descends.
func (c *collector) visit(n *ts.Node, up ancestors) (frame, bool) {
	c.up = up
	k := c.g.kindOf(n)
	if r := rules[k]; r != nil {
		r(c, n)
	}
	return newFrame(n, k, up.Up(1)), true
}
