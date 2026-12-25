package initcmd

import (
	"errors"
	"fmt"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// ErrInternal reports a bug: Build produced a configuration that does not
// pass its own validation. Any other error of Build is about the answers.
var ErrInternal = errors.New("internal: built config is invalid")

// ErrNoItems reports a language left without an item it supports, so an
// interactive caller can re-ask the item question naming the language.
type ErrNoItems struct {
	Language config.Language
}

// Error names the language left without items.
func (e ErrNoItems) Error() string {
	return fmt.Sprintf("%s is left with no item it supports; pick at least one", e.Language)
}

// Build turns a into a complete configuration for the languages in specs:
// each language's Spec.Defaults, narrowed or overridden by the answers. The
// second return value carries non-blocking findings, e.g. a limit outside
// the recommended band. The result always passes config.Validate with zero
// errors; anything else is a bug and comes back as an internal error.
func Build(a Answers, specs []config.LanguageSpec) (*config.Config, []string, error) {
	a, warnings, err := normalize(a, specs)
	if err != nil {
		return nil, nil, err
	}
	items, err := itemsByLanguage(a, specs)
	if err != nil {
		return nil, nil, err
	}
	cfg := assemble(a, items, specs)
	if issues := config.Validate(cfg, specs).Errors(); len(issues) > 0 {
		return nil, nil, fmt.Errorf("%w: %v", ErrInternal, issues)
	}
	return cfg, warnings, nil
}
