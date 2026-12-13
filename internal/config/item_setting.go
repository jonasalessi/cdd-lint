package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// UnmarshalYAML reads `item_id: 1` or `item_id: {points: 1, applies_to:
// production}`. A missing applies_to means both sides.
func (s *ItemSetting) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		return s.decodeMapping(n)
	}
	points, err := decodeInteger(n, "points")
	*s = ItemSetting{Points: points, AppliesTo: SideBoth}
	return err
}

// decodeMapping reads the mapping form key by key, so every error names the
// line of the document it is on.
func (s *ItemSetting) decodeMapping(n *yaml.Node) error {
	*s = ItemSetting{AppliesTo: SideBoth}
	hasPoints := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i]
		if err := s.decodeKey(key, n.Content[i+1]); err != nil {
			return err
		}
		hasPoints = hasPoints || key.Value == "points"
	}
	if !hasPoints {
		return fmt.Errorf("line %d: points is required", n.Line)
	}
	return nil
}

// decodeKey reads one key of the mapping form.
func (s *ItemSetting) decodeKey(key, value *yaml.Node) error {
	var err error
	switch key.Value {
	case "points":
		s.Points, err = decodeInteger(value, "points")
	case "applies_to":
		err = value.Decode(&s.AppliesTo)
	default:
		err = fmt.Errorf("line %d: unknown item setting %q; expected points or applies_to", key.Line, key.Value)
	}
	return err
}
