package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// YAML short tags of the scalars the decoders check.
const (
	tagNull = "!!null"
	tagInt  = "!!int"
)

// decodeInteger reads the integer scalar a setting called what holds. yaml
// decodes 1.9 into an int as 1 without an error, so anything but an integer
// is refused.
func decodeInteger(n *yaml.Node, what string) (int, error) {
	if n.ShortTag() == tagNull {
		return 0, fmt.Errorf("line %d: %s is missing", n.Line, what)
	}
	if n.Kind != yaml.ScalarNode || n.ShortTag() != tagInt {
		return 0, fmt.Errorf("line %d: %s %q must be an integer", n.Line, what, n.Value)
	}
	var v int
	err := n.Decode(&v)
	return v, err
}
