package analyze

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// fileFilter claims a root-relative path for the configured language its
// extension names, when the include and exclude patterns keep the path.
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

// file claims one root-relative path for the language its extension names,
// or says why the run does not analyze it.
func (f fileFilter) file(rel string) (candidate, error) {
	lang, claimed := f.byExt[strings.ToLower(path.Ext(rel))]
	if !claimed {
		return candidate{}, ineligibleError{fmt.Sprintf("%s: no configured language claims this file", rel)}
	}
	if !f.matcher.Match(rel) {
		return candidate{}, ineligibleError{fmt.Sprintf("%s is excluded by the configuration", rel)}
	}
	return candidate{path: rel, lang: lang}, nil
}

// excluded reports whether an exclude pattern matches rel.
func (f fileFilter) excluded(rel string) bool {
	return f.matcher.Excluded(rel)
}
