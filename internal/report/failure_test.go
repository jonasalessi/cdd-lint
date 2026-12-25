package report

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestWriteFailure(t *testing.T) {
	known := Failure{
		Code: "E1002", Title: "Configuration file is invalid", Message: "a.yaml\nV3 <\x1b>",
		Hint: "Correct it.", DocsURL: "https://example.com/errors.md#e1002",
	}
	tests := map[string]struct {
		format  string
		failure Failure
		want    string
	}{
		"json": {config.FormatJSON, known, `{
  "error": {
    "code": "E1002",
    "title": "Configuration file is invalid",
    "message": "a.yaml\nV3 \u003c\u001b\u003e",
    "hint": "Correct it.",
    "docs_url": "https://example.com/errors.md#e1002"
  }
}
`},
		"json without an entry": {config.FormatJSON, Failure{Message: "m"}, `{
  "error": {
    "message": "m"
  }
}
`},
		"xml": {config.FormatXML, known, `<?xml version="1.0" encoding="UTF-8"?>
<error code="E1002">
  <title>Configuration file is invalid</title>
  <message>a.yaml&#xA;V3 &lt;` + "\uFFFD" + `&gt;</message>
  <hint>Correct it.</hint>
  <docs_url>https://example.com/errors.md#e1002</docs_url>
</error>
`},
		"xml without an entry": {config.FormatXML, Failure{Message: "m"}, `<?xml version="1.0" encoding="UTF-8"?>
<error>
  <message>m</message>
</error>
`},
		"markdown": {config.FormatMarkdown, known, "# cdd check\n\n## Error\n\n" +
			"**Configuration file is invalid** (`E1002`)\n\n" +
			"    a.yaml\n    V3 <\\x1b>\n\n" +
			"Hint: Correct it.\n\nReference: <https://example.com/errors.md#e1002>\n"},
		"markdown without an entry": {
			config.FormatMarkdown, Failure{Message: "m"},
			"# cdd check\n\n## Error\n\n    m\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, WriteFailure(&out, tt.format, tt.failure))
			assert.Equal(t, tt.want, out.String())
		})
	}
	assert.Error(t, WriteFailure(&bytes.Buffer{}, config.FormatConsole, known))
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestWriteFailurePassesAWriteErrorOn(t *testing.T) {
	for _, format := range []string{config.FormatJSON, config.FormatXML, config.FormatMarkdown} {
		assert.EqualError(t, WriteFailure(brokenWriter{}, format, Failure{Message: "m"}), "closed", format)
	}
}
