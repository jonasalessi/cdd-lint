package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
	"github.com/jonasalessi/cdd-lint/internal/prompt"
)

// initAnswers gathers the defaults and, on a terminal, lets the interview
// adjust them; without one the defaults are the answers.
func initAnswers(
	c *cobra.Command,
	given initcmd.Answers,
	scanTimeout time.Duration,
	specs []config.LanguageSpec,
	interactive bool,
) (initcmd.Answers, error) {
	answers, det, err := gatherDefaults(c.Context(), given, scanTimeout, specs)
	if err != nil {
		return answers, err
	}
	if !interactive {
		return acceptedDefaults(c, answers, det, scanTimeout)
	}
	answers, err = prompt.Run(answers, det, specs)
	return answers, interviewError(err)
}

// acceptedDefaults takes the defaults of a run without a terminal as they
// are, warning when the language scan was cut short. They must name at least
// one language, since nobody is there to pick one.
func acceptedDefaults(
	c *cobra.Command,
	answers initcmd.Answers,
	det detect.Detected,
	scanTimeout time.Duration,
) (initcmd.Answers, error) {
	if det.Truncated {
		fmt.Fprintf(c.ErrOrStderr(), "warning: language scan stopped after %s; detection may be incomplete\n",
			scanTimeout)
	}
	if len(answers.Languages) == 0 {
		return answers, clierror.NewNoLanguage()
	}
	return answers, nil
}
