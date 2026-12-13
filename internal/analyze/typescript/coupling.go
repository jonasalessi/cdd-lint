package typescript

import (
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// couplings counts what the mentions and the parents of a segment name in
// the project table.
type couplings struct {
	path   string
	mode   config.UnitMode
	names  *moduleNames
	ledger *ledger
}

// mention counts a mention of a project type, keyed by the type, and of an
// external name under the optional items. A project function, constant or
// module is seen but never counted. owner is the type the segment declares.
func (c *couplings) mention(owner *typeOwner, ref nameRef) {
	s := c.names.lookupRef(ref)
	switch s.kind {
	case symType:
		c.typeMention(owner, ref, s)
	case symFunction, symConstant, symNamespace:
		c.ledger.sight(config.ConstructProjectFunction, ref.at)
	case symExternal:
		c.ledger.keyed(s.item, s.key, ref.at)
	}
}

// typeMention counts a project type unless it is part of the unit: in
// file mode every type of the file is, in type mode only the unit's own.
func (c *couplings) typeMention(owner *typeOwner, ref nameRef, s symbol) {
	if c.isPartOfUnit(owner, s) {
		return
	}
	c.ledger.keyed(config.ItemContextualCoupling, s.typeKey(), ref.at)
	c.ledger.sight(config.ConstructProjectType, ref.at)
}

// isPartOfUnit reports whether the type s belongs to the unit of owner.
func (c *couplings) isPartOfUnit(owner *typeOwner, s symbol) bool {
	if s.scope != c.path {
		return false
	}
	return c.mode == config.UnitFile || (owner != nil && owner.name == s.name)
}

// parent counts the extends of a project class. A parent from a package,
// or one the analyzer cannot resolve, does not count.
func (c *couplings) parent(ref nameRef) {
	if c.names.lookupRef(ref).kind != symType {
		return
	}
	c.ledger.occur(config.ItemInheritance, ref.at)
}
