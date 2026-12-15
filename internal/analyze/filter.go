package analyze

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// fileFilter claims a root-relative path for the configured language its
// extension names, and tells whether the include and exclude patterns keep
// the path for measuring.
type fileFilter struct {
	byExt   map[string]config.Language
	matcher *matcher
}

// errIneligible marks a named file the run would pass over in a walk.
var errIneligible = errors.New("ineligible")

// ineligibleError says why one named file is not analyzed. It matches
// errIneligible through errors.Is while keeping its own message.
type ineligibleError struct{ reason string }

func (e ineligibleError) Error() string      { return e.reason }
func (ineligibleError) Is(target error) bool { return target == errIneligible }

// claim returns the candidate of one root-relative path when a configured
// language claims its extension. The candidate is measured when the include
// and exclude patterns keep it; otherwise it only feeds the project table.
func (f fileFilter) claim(rel string) (candidate, bool) {
	lang, claimed := f.byExt[strings.ToLower(path.Ext(rel))]
	return candidate{path: rel, lang: lang, measured: f.matcher.Match(rel)}, claimed
}

// file claims one root-relative path the run measures, or says why the run
// does not measure it.
func (f fileFilter) file(rel string) (candidate, error) {
	c, claimed := f.claim(rel)
	if !claimed {
		return candidate{}, ineligibleError{fmt.Sprintf("%s: no configured language claims this file", rel)}
	}
	if !c.measured {
		return candidate{}, ineligibleError{fmt.Sprintf("%s is excluded by the configuration", rel)}
	}
	return c, nil
}

// excluded reports whether an exclude pattern matches rel.
func (f fileFilter) excluded(rel string) bool {
	return f.matcher.Excluded(rel)
}
