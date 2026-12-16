package jvm

import (
	ts "github.com/tree-sitter/go-tree-sitter"
)

// MaxChainSegments is the most segments the dotted name of a chain of
// accesses or a qualified name keeps. A longer name records no reference:
// its path would resolve to nothing (see maxPathSegments), and the rule
// reading it stops after this many segments.
const MaxChainSegments = maxPathSegments

// Chain tells the outermost access of a chain, such as the `.label` of
// `Plan.GOLD.label`, from the accesses inside it; or the outermost
// qualified name, such as `com.acme.Money`, from its qualifiers. A walk in
// document order meets the outermost first and its receiver right after,
// so the rule reads the whole name once, from the top, and skips the rest.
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
