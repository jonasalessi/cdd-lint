package cmd

import (
	"context"
	"time"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

// gatherDefaults runs language and package detection and fills what the
// flags left open; a given answer always wins over a detected value.
func gatherDefaults(
	ctx context.Context,
	given initcmd.Answers,
	scanTimeout time.Duration,
	specs []config.LanguageSpec,
) (initcmd.Answers, detect.Detected, error) {
	if scanTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, scanTimeout)
		defer cancel()
	}
	det, err := detect.Languages(ctx, ".", specs)
	if err != nil {
		return initcmd.Answers{}, det, err
	}
	return withDetected(ctx, given, det, specs)
}

// withDetected fills what the flags left open from detection: the languages
// it found and, without --packages, the package prefixes of each one. A
// package scan cut short by the time budget marks det as truncated.
func withDetected(
	ctx context.Context,
	a initcmd.Answers,
	det detect.Detected,
	specs []config.LanguageSpec,
) (initcmd.Answers, detect.Detected, error) {
	if len(a.Languages) == 0 {
		a.Languages = det.Languages(specs)
	}
	if len(a.Packages) > 0 {
		return a, det, nil
	}
	byLanguage, truncated, err := detectPackages(ctx, a.Languages, specs)
	a.PackagesByLanguage = byLanguage
	det.Truncated = det.Truncated || truncated
	return a, det, err
}
