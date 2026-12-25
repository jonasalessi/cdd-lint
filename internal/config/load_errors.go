package config

import "fmt"

// ParseError reports a configuration file that was read and then refused.
type ParseError struct {
	Path string
	Err  error
}

func (e *ParseError) Error() string { return "config: " + e.Detail() }

// Unwrap returns what is wrong with the content.
func (e *ParseError) Unwrap() error { return e.Err }

// Detail names the file and what is wrong in it.
func (e *ParseError) Detail() string { return fmt.Sprintf("%s: %v", e.Path, e.Err) }

// VersionError reports a document of another schema version. Nobody keeps
// an old file: cdd init writes the current schema.
type VersionError struct{ Got int }

func (e VersionError) Error() string { return e.Reason() + "; run " + e.Remedy() }

// Reason names the two versions.
func (e VersionError) Reason() string {
	return fmt.Sprintf("version: got %d, want %d", e.Got, SchemaVersion)
}

// Remedy is the command that replaces the file and what it does, to follow
// the word "run".
func (VersionError) Remedy() string {
	return fmt.Sprintf("`cdd init --force` to replace the file with a configuration of version %d. "+
		"It keeps none of the old settings: %s maps them", SchemaVersion, upgradeGuide)
}

// upgradeGuide is where the mapping from an old configuration is written.
const upgradeGuide = "https://github.com/jonasalessi/cdd-lint/blob/main/docs/upgrading.md"
