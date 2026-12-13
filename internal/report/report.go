// Package report renders the outcome of an analysis run in the formats
// reporter.format allows: console, json, xml and markdown. Every format
// carries the same document — the model in schema.go — so switching format
// changes the shape of the output, never its content.
package report

import (
	"bytes"
	"fmt"
	"io"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// Write renders res to w in the given format. An unknown format is an error
// naming it.
func Write(w io.Writer, format string, res analyze.RunResult, opts Options) error {
	doc := newReport(res, opts)
	switch format {
	case config.FormatConsole:
		return renderConsole(w, doc)
	case config.FormatJSON:
		return renderJSON(w, doc)
	case config.FormatXML:
		return renderXML(w, doc)
	case config.FormatMarkdown:
		return renderMarkdown(w, doc)
	default:
		return fmt.Errorf("unknown reporter format %q", format)
	}
}

// Emit renders res as r asks and returns the path it wrote. A nil
// r.OutputFile means stdout and the returned path is empty; otherwise the
// file is created or truncated, its parent directory must already exist,
// and the caller can print the returned path as a receipt.
func Emit(stdout io.Writer, r config.Reporter, res analyze.RunResult, opts Options) (string, error) {
	if r.OutputFile == nil {
		return "", Write(stdout, r.Format, res, opts)
	}
	var buf bytes.Buffer
	if err := Write(&buf, r.Format, res, opts); err != nil {
		return "", err
	}
	path, err := outputPath(res.Root, *r.OutputFile)
	if err != nil {
		return "", err
	}
	if err := writeFile(res.Root, path, buf.Bytes()); err != nil {
		return "", err
	}
	return path, nil
}
