package analyze

import (
	"fmt"
	"regexp"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// sides tells test files from production files by the tests globs.
type sides struct {
	tests []*regexp.Regexp
}

// newSides compiles the tests list of a configuration.
func newSides(tests []string) (sides, error) {
	compiled, err := compilePatterns(tests)
	if err != nil {
		return sides{}, fmt.Errorf("tests: %w", err)
	}
	return sides{tests: compiled}, nil
}

// Of returns SideTest for a path the tests globs match, else
// SideProduction.
func (s sides) Of(path string) config.Side {
	if matchesAny(s.tests, path) {
		return config.SideTest
	}
	return config.SideProduction
}
