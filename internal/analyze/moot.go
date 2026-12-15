package analyze

// mootDoubt reports whether the answer to d cannot change the ICP of a unit
// scored with s: d names the item it would count as instead, and that item
// is not configured for the unit's file, or adds the same as the item d
// counts as now.
func mootDoubt(d Doubt, s unitScoring) bool {
	if d.Instead == "" {
		return false
	}
	if _, configured := s.settings[d.Instead]; !configured {
		return true
	}
	return s.value(d.Counted) == s.value(d.Instead)
}
