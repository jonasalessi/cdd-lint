package report

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Failure is the document a run without a report leaves in its place. Only
// Message is always there: the other fields belong to the failures of the
// error reference.
type Failure struct {
	XMLName xml.Name `json:"-" xml:"error"`
	// Code identifies the failure and never changes meaning.
	Code string `json:"code,omitempty" xml:"code,attr,omitempty"`
	// Title says what happened in a few words.
	Title string `json:"title,omitempty" xml:"title,omitempty"`
	// Message says why, with the actual values and paths.
	Message string `json:"message" xml:"message"`
	// Hint is the next step for the user.
	Hint string `json:"hint,omitempty" xml:"hint,omitempty"`
	// DocsURL is the section of the error reference about the code.
	DocsURL string `json:"docs_url,omitempty" xml:"docs_url,omitempty"`
}

// WriteFailure renders f to w in the given format. The console format has
// no document for it: its reader sees the message on stderr.
func WriteFailure(w io.Writer, format string, f Failure) error {
	switch format {
	case config.FormatJSON:
		return failureJSON(w, f)
	case config.FormatXML:
		return failureXML(w, f)
	case config.FormatMarkdown:
		return failureMarkdown(w, f)
	default:
		return fmt.Errorf("no failure document in format %q", format)
	}
}

// failureJSON puts the failure under the key "error", which no report has.
func failureJSON(w io.Writer, f Failure) error {
	data, err := json.MarshalIndent(map[string]Failure{"error": f}, "", jsonIndent)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

func failureXML(w io.Writer, f Failure) error {
	data, err := xml.MarshalIndent(f, "", xmlIndent)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s%s\n", xml.Header, data)
	return err
}

// failureMarkdown shows the message as an indented code block, which text
// from a project cannot close.
func failureMarkdown(w io.Writer, f Failure) error {
	p := &printer{w: w}
	p.printf("# cdd check\n\n## Error\n\n")
	if f.Code != "" {
		p.printf("**%s** (`%s`)\n\n", f.Title, f.Code)
	}
	message := EscapeControlMultiline(f.Message)
	p.printf("    %s\n", strings.ReplaceAll(message, "\n", "\n    "))
	if f.Code != "" {
		p.printf("\nHint: %s\n\nReference: <%s>\n", f.Hint, f.DocsURL)
	}
	return p.err
}
