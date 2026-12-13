package cmd

import (
	"context"
	"errors"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// detectPackages runs the package detection of every language in langs and
// returns the prefixes found per language. A scan the time budget cuts short
// keeps what it found and reports truncated instead of an error.
func detectPackages(
	ctx context.Context,
	langs []config.Language,
	specs []config.LanguageSpec,
) (byLanguage map[config.Language][]string, truncated bool, err error) {
	byLanguage = make(map[config.Language][]string, len(langs))
	for _, lang := range langs {
		spec, ok := config.FindSpec(specs, lang)
		if !ok {
			continue // initcmd.Build reports the unknown id
		}
		pkgs, scanErr := spec.DetectPackages(ctx, ".")
		if len(pkgs) > 0 {
			byLanguage[lang] = pkgs
		}
		if cutShort(scanErr) {
			return byLanguage, true, nil
		}
		if scanErr != nil {
			return byLanguage, false, scanErr
		}
	}
	return byLanguage, false, nil
}

// cutShort reports whether err is the scan's time budget running out.
func cutShort(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
