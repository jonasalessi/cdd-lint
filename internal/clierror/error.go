// Package clierror is the catalog of the failures a user of cdd can fix.
// Each one has a stable code, says what happened and why, and names the
// next step.
package clierror

import (
	"fmt"
	"strings"
)

// referenceURL is the page that explains every code.
const referenceURL = "https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md"

// Def is one entry of the catalog.
type Def struct {
	// Code identifies the failure and never changes meaning.
	Code string
	// Title says what happened in a few words.
	Title string
}

// DocsURL is the section of the reference page about the code.
func (d Def) DocsURL() string {
	return referenceURL + "#" + strings.ToLower(d.Code)
}

// Error is one occurrence of a cataloged failure.
type Error struct {
	Def Def
	// Message says why, with the actual values and paths.
	Message string
	// Hint is the next step for the user.
	Hint string
	// Cause is the error behind this one, or nil.
	Cause error
}

// Error is the failure in one sentence, without the hint, so that it reads
// well inside another error.
func (e *Error) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Def.Code, e.Def.Title, e.Message)
}

// Unwrap returns the error behind this one.
func (e *Error) Unwrap() error { return e.Cause }

// Text is what the terminal shows: the failure, its hint and the link to
// the reference page.
func (e *Error) Text() string {
	return fmt.Sprintf("%s\n\n  Hint: %s\n  Reference: %s", e.Error(), e.Hint, e.Def.DocsURL())
}
