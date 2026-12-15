package analyze

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// matcher decides which files a run analyzes. An empty include list
// includes everything, and exclude always wins over include. The defaults
// for tests and generated code are not built in: cdd init writes them into
// the configuration, so the matcher only ever reads what the file says.
type matcher struct {
	include []*regexp.Regexp
	exclude []*regexp.Regexp
}

// newMatcher compiles the include and exclude entries of a configuration.
// An entry prefixed with config.RegexPrefix is a Go RE2 regex matched
// anywhere in the path; every other entry is a glob, with the optional
// config.GlobPrefix, matched against the whole path.
func newMatcher(include, exclude []string) (*matcher, error) {
	in, err := compilePatterns(include)
	if err != nil {
		return nil, fmt.Errorf("include: %w", err)
	}
	ex, err := compilePatterns(exclude)
	if err != nil {
		return nil, fmt.Errorf("exclude: %w", err)
	}
	return &matcher{include: in, exclude: ex}, nil
}

// Match reports whether the file at path is analyzed. path is
// slash-separated and relative to the configuration file.
func (m *matcher) Match(path string) bool {
	if matchesAny(m.exclude, path) {
		return false
	}
	return len(m.include) == 0 || matchesAny(m.include, path)
}

// Excluded reports whether an exclude entry matches path.
func (m *matcher) Excluded(path string) bool {
	return matchesAny(m.exclude, path)
}

// matchesAny reports whether at least one pattern matches path.
func matchesAny(patterns []*regexp.Regexp, path string) bool {
	for _, p := range patterns {
		if p.MatchString(path) {
			return true
		}
	}
	return false
}

// compilePatterns compiles one include or exclude list.
func compilePatterns(list []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(list))
	for _, entry := range list {
		compiled, err := compilePattern(entry)
		if err != nil {
			return nil, err
		}
		out = append(out, compiled)
	}
	return out, nil
}

// compilePattern turns one entry into a regexp, honoring the two prefixes
// of the schema.
func compilePattern(entry string) (*regexp.Regexp, error) {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return nil, errors.New("empty pattern")
	}
	if expr, ok := strings.CutPrefix(entry, config.RegexPrefix); ok {
		compiled, err := regexp.Compile(expr)
		if err != nil {
			return nil, fmt.Errorf("invalid regex %q: %w", expr, err)
		}
		return compiled, nil
	}
	glob, _ := strings.CutPrefix(entry, config.GlobPrefix)
	for strings.HasPrefix(glob, "./") {
		glob = strings.TrimPrefix(glob, "./")
	}
	return compileGlob(glob)
}
