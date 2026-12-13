package config

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// itemSettingDoc is the mapping form of an item setting.
type itemSettingDoc struct {
	Points    yaml.Node `yaml:"points"`
	AppliesTo Side      `yaml:"applies_to"`
}

// UnmarshalYAML reads `item_id: 1` or `item_id: {points: 1, applies_to:
// production}`. A missing applies_to means both sides.
func (s *ItemSetting) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		points, err := decodePoints(n)
		*s = ItemSetting{Points: points, AppliesTo: SideBoth}
		return err
	}
	return s.decodeMapping(n)
}

func (s *ItemSetting) decodeMapping(n *yaml.Node) error {
	var doc itemSettingDoc
	if err := decodeStrict(n, &doc); err != nil {
		return err
	}
	if doc.Points.Kind == 0 {
		return fmt.Errorf("line %d: points is required", n.Line)
	}
	points, err := decodePoints(&doc.Points)
	*s = ItemSetting{Points: points, AppliesTo: doc.AppliesTo}
	if s.AppliesTo == "" {
		s.AppliesTo = SideBoth
	}
	return err
}

// decodePoints reads an integer. yaml would truncate 0.5 to 0 silently, so
// anything but an integer scalar is an error.
func decodePoints(n *yaml.Node) (int, error) {
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!int" {
		return 0, fmt.Errorf("line %d: points %q must be an integer", n.Line, n.Value)
	}
	var points int
	err := n.Decode(&points)
	return points, err
}

// decodeStrict decodes a mapping node and rejects a key the target does not
// know, the way Parse does for the whole document.
func decodeStrict(n *yaml.Node, out any) error {
	raw, err := yaml.Marshal(n)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("line %d: %w", n.Line, err)
	}
	return nil
}
