package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSweepSeesTheInnermostBindingAroundEachMention links a statement whose
// root holds a block with an inner node, and a sibling of the block, and
// looks names up from the inner node and then from the sibling.
func TestSweepSeesTheInnermostBindingAroundEachMention(t *testing.T) {
	s := newLocalScopes()
	root := s.link(1, nil)
	block := s.link(2, root)
	inner := s.link(3, block)
	sibling := s.link(4, root)
	s.declareValue(1, "x", bound(bindingUnknown))
	s.declareValue(2, "x", bound(bindingFunction))
	s.declareType(3, "T", true)

	view := s.sweep()
	b, ok := view.value(inner, "x")
	require.True(t, ok)
	assert.Equal(t, bindingFunction, b.kind, "the block hides the root")
	alias, ok := view.localType(inner, "T")
	assert.True(t, ok)
	assert.True(t, alias)

	b, ok = view.value(sibling, "x")
	require.True(t, ok)
	assert.Equal(t, bindingUnknown, b.kind, "the block is left")
	_, ok = view.localType(sibling, "T")
	assert.False(t, ok)
	_, ok = view.value(sibling, "y")
	assert.False(t, ok)
}

// TestResetForgetsTheLinks starts the next statement's links from the
// first walk order.
func TestResetForgetsTheLinks(t *testing.T) {
	s := newLocalScopes()
	s.link(1, nil)
	s.reset()
	assert.Zero(t, s.link(2, nil).order)
}
