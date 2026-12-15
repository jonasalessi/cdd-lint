package prompt

import (
	"errors"
	"strconv"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// validateLanguages requires at least one language.
func validateLanguages(selected []config.Language) error {
	if len(selected) == 0 {
		return errors.New("pick at least one language")
	}
	return nil
}

// validateItems requires at least one item.
func validateItems(selected []config.ItemID) error {
	if len(selected) == 0 {
		return errors.New("pick at least one item")
	}
	return nil
}

// validateLimit accepts a whole number of at least 1 or an empty input,
// which keeps the default of the project type.
func validateLimit(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil {
		return errors.New("enter a whole number")
	}
	if limit < 1 {
		return errors.New("the limit must be at least 1")
	}
	return nil
}
