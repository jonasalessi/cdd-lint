package jvm

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestCloneCoversCopiesEveryList(t *testing.T) {
	covers := map[config.ItemID][]config.ConstructID{
		config.ItemLoop:            {config.ConstructLoop, config.ConstructNestedLoop},
		config.ItemLogicalOperator: {config.ConstructLogicalOperator},
	}
	clone := CloneCovers(covers)
	assert.Equal(t, covers, clone)
	clone[config.ItemLoop][0] = config.ConstructIf
	delete(clone, config.ItemLogicalOperator)
	assert.Equal(t, config.ConstructLoop, covers[config.ItemLoop][0], "a list of the copy is its own")
	assert.Contains(t, covers, config.ItemLogicalOperator, "the copy is its own map")
}

func TestOnePointEachGivesEveryItemOnePointOnBothSides(t *testing.T) {
	got := OnePointEach([]config.ItemID{config.ItemLoop, config.ItemInheritance})
	one := config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	assert.Equal(t, map[config.ItemID]config.ItemSetting{config.ItemLoop: one, config.ItemInheritance: one}, got)
}
