package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// UnmarshalYAML keeps the pattern order of the document, which a Go map
// would lose.
func (p *PatternItems) UnmarshalYAML(n *yaml.Node) error {
	var out PatternItems
	err := eachPair(n, func(key string, value *yaml.Node) error {
		if err := requireItemValues(value); err != nil {
			return err
		}
		var settings map[ItemID]ItemSetting
		if err := value.Decode(&settings); err != nil {
			return err
		}
		out = append(out, PatternItem{Pattern: key, Items: settings})
		return nil
	})
	if err != nil {
		return err
	}
	*p = out
	return nil
}

// UnmarshalYAML keeps the pattern order of the document.
func (p *PatternLimits) UnmarshalYAML(n *yaml.Node) error {
	var out PatternLimits
	err := eachPair(n, func(key string, value *yaml.Node) error {
		limit, err := decodeInteger(value, "limit")
		if err != nil {
			return err
		}
		out = append(out, PatternLimit{Pattern: key, Limit: limit})
		return nil
	})
	if err != nil {
		return err
	}
	*p = out
	return nil
}

// requireItemValues refuses an item written without a value, which yaml
// would decode as zero points without calling ItemSetting.UnmarshalYAML.
func requireItemValues(items *yaml.Node) error {
	for i := 0; i+1 < len(items.Content); i += 2 {
		if items.Content[i+1].ShortTag() == tagNull {
			return fmt.Errorf("line %d: item %q has no points", items.Content[i].Line, items.Content[i].Value)
		}
	}
	return nil
}

// eachPair walks the key/value pairs of a mapping node in document order.
// A null node is an empty mapping; anything else is an error naming the line.
func eachPair(n *yaml.Node, fn func(key string, value *yaml.Node) error) error {
	if n.Tag == tagNull {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: expected a mapping of patterns", n.Line)
	}
	seen := make(map[string]int, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if first, dup := seen[k.Value]; dup {
			return fmt.Errorf("line %d: pattern %q already defined at line %d", k.Line, k.Value, first)
		}
		seen[k.Value] = k.Line
		if err := fn(k.Value, v); err != nil {
			return err
		}
	}
	return nil
}
