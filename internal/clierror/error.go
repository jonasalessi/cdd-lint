// Package clierror is the catalog of the failures a user of cdd can fix.
// Each one has a stable code, says what happened and why, and names the
// next step.
package clierror

import (
	"errors"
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

// Text is what the terminal shows for err. A cataloged failure comes with
// its hint and the link to the reference page; any other is its message.
func Text(err error) string {
	known, ok := errors.AsType[*Error](err)
	if !ok {
		return markContinuation(err.Error())
	}
	return fmt.Sprintf("%s\n\n  Hint: %s\n  Reference: %s",
		markContinuation(known.Error()), known.Hint, known.Def.DocsURL())
}

// continuationMark starts every line of a message after the first.
const continuationMark = "\n  | "

// markContinuation sets the further lines of a message apart from the hint
// and the reference. A message can quote a name from the project under
// analysis, and a line break in that name must not forge either of them.
//
// A tab that indents a line, as in cobra's command suggestions, becomes
// spaces: the terminal output spells out every tab it is given.
func markContinuation(message string) string {
	message = strings.ReplaceAll(strings.TrimRight(message, "\n"), "\n\t", "\n  ")
	return strings.ReplaceAll(message, "\n", continuationMark)
}
