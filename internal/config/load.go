package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// Load reads and parses the file at path. A missing file wraps
// os.ErrNotExist so callers can tell it apart from a malformed one, which
// is a ParseError;
// anything but a regular file, or one over regularfile.MaxSize, is refused
// unread.
func Load(path string) (*Config, error) {
	data, err := regularfile.Read(path)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	cfg, err := Parse(bytes.NewReader(data))
	if err != nil {
		return nil, &ParseError{Path: path, Err: err}
	}
	return cfg, nil
}

// requiredKeys are the top-level keys every configuration must hold.
var requiredKeys = []string{
	"version", "project_type", "units", "items", "icp-limits", "enforcement", "reporter",
}

// Parse decodes a cdd.config.yaml document. A version other than
// SchemaVersion is refused before anything else, so an old file gets one
// clear message instead of a list of unknown keys. Unknown keys and missing
// required keys are an error, and pattern lists keep their document order.
func Parse(r io.Reader) (*Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	top, err := topMapping(data)
	if err != nil {
		return nil, err
	}
	if err := checkVersion(top); err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, checkRequired(top)
}

// topMapping returns the top-level mapping of a document.
func topMapping(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, errors.New("empty document")
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: expected a mapping of settings", top.Line)
	}
	return top, nil
}

// checkVersion refuses a document whose version is not SchemaVersion.
func checkVersion(top *yaml.Node) error {
	value := valueOf(top, "version")
	if value == nil {
		return nil
	}
	var version int
	if err := value.Decode(&version); err != nil {
		return fmt.Errorf("line %d: version: %w", value.Line, err)
	}
	if version != SchemaVersion {
		return VersionError{Got: version}
	}
	return nil
}

// checkRequired reports the first required key the document lacks.
func checkRequired(top *yaml.Node) error {
	for _, key := range requiredKeys {
		if valueOf(top, key) == nil {
			return fmt.Errorf("missing required key %q", key)
		}
	}
	return nil
}

// valueOf returns the value of key in a mapping node, or nil.
func valueOf(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}
