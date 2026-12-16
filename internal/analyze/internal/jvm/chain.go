package jvm

import (
	ts "github.com/tree-sitter/go-tree-sitter"
)

// MaxChainSegments is the most segments the dotted name of a chain of
// accesses keeps. A longer name records no reference: its path would
// resolve to nothing (see maxPathSegments), and the rule reading the chain
// stops after this many accesses.
const MaxChainSegments = maxPathSegments

// Chain tells the outermost access of a chain, such as the `.label` of
// `Plan.GOLD.label`, from the accesses inside it. A walk in document order
// meets the outermost access first and its receiver right after, so the
// rule reads the whole chain once, from the top, and skips the rest.
type Chain struct {
	receiver uintptr
}

// Outermost reports whether access is the outermost access of its chain,
// and remembers receiver as an access inside the same chain.
func (ch *Chain) Outermost(access, receiver *ts.Node) bool {
	outermost := access.Id() != ch.receiver
	ch.receiver = 0
	if receiver != nil {
		ch.receiver = receiver.Id()
	}
	return outermost
}
