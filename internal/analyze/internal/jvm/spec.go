package jvm

import (
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// SharedTable is the project table Java and Kotlin share: a Java class
// names a Kotlin class of the same package, and the other way around.
const SharedTable = "jvm"

// CloneCovers returns a deep copy of a language's covers table, so a spec
// can hand out copies.
func CloneCovers(covers map[config.ItemID][]config.ConstructID) map[config.ItemID][]config.ConstructID {
	out := make(map[config.ItemID][]config.ConstructID, len(covers))
	for id, constructs := range covers {
		out[id] = slices.Clone(constructs)
	}
	return out
}

// OnePointEach returns the default settings of ids: 1 point, both sides.
func OnePointEach(ids []config.ItemID) map[config.ItemID]config.ItemSetting {
	out := make(map[config.ItemID]config.ItemSetting, len(ids))
	for _, id := range ids {
		out[id] = config.ItemSetting{Points: 1, AppliesTo: config.SideBoth}
	}
	return out
}
