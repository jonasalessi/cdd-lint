package report

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestEscapeControl(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"printable ascii":     {"src/a b.go", "src/a b.go"},
		"non-ascii letters":   {"café/日本語.go", "café/日本語.go"},
		"escape":              {"a\x1b[2Jb", `a\x1b[2Jb`},
		"carriage return":     {"a\rb", `a\rb`},
		"line feed":           {"a\nb", `a\nb`},
		"delete":              {"a\x7fb", `a\x7fb`},
		"c1 control":          {"a\u0085b", `a\u0085b`},
		"invalid utf-8 byte":  {"a\xffb", `a\xffb`},
		"backslash unchanged": {`a\b`, `a\b`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, EscapeControl(tc.in))
		})
	}
}

func TestEscapeControlMultiline(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"printable ascii":     {"line 1\nline 2", "line 1\nline 2"},
		"non-ascii letters":   {"café\n日本語", "café\n日本語"},
		"escape and newline":  {"a\x1b[31mRED\x1b[0m\nb", "a\\x1b[31mRED\\x1b[0m\nb"},
		"carriage return":     {"a\r\nb", "a\\r\nb"},
		"delete":              {"a\x7fb", `a\x7fb`},
		"c1 nel":              {"a\u0085b", `a\u0085b`},
		"c1 csi":              {"a\u009b31mb", `a\u009b31mb`},
		"invalid utf-8 byte":  {"a\xff\nb", "a\\xff\nb"},
		"backslash unchanged": {`a\b`, `a\b`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, EscapeControlMultiline(tc.in))
		})
	}
}

// hostileRun puts a control character in every project-derived string the
// console report prints.
func hostileRun() analyze.RunResult {
	const hostile = "\x1b[2J"
	unit := checkoutServiceUnit()
	unit.Name = "Name" + hostile
	unit.Files = []string{"decl" + hostile, "extra" + hostile}
	unit.Occurrences[0].Path = "occ" + hostile
	res := fullRun()
	res.Root = "/root" + hostile
	res.Warnings = []string{"run" + hostile}
	res.Files = []analyze.FileReport{{
		Path: "file" + hostile, Language: fixtureLanguage,
		Units: []analyze.UnitReport{unit}, Warnings: []string{"warn" + hostile},
	}}
	res.Uncovered[0].Example.Path = "example" + hostile
	return res
}

func TestConsoleEscapesProjectDerivedStrings(t *testing.T) {
	got := renderWith(t, config.FormatConsole, hostileRun(), Options{All: true, Explain: true})

	assert.NotContains(t, got, "\x1b")
	path := "testdata/golden/console-escaped.txt"
	if updateGolden() {
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run go test ./internal/report -update to create it")
	assert.Equal(t, string(want), got)
}

func TestMarkdownEscapesProjectDerivedStrings(t *testing.T) {
	got := renderWith(t, config.FormatMarkdown, hostileRun(), Options{All: true, Explain: true})

	assert.NotContains(t, got, "\x1b")
	path := "testdata/golden/markdown-escaped.md"
	if updateGolden() {
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run go test ./internal/report -update to create it")
	assert.Equal(t, string(want), got)
}

func TestMarkdownEscapesC1ControlInFileWarnings(t *testing.T) {
	res := fullRun()
	res.Files[0].Path = "file\u009b[31m.ts"
	res.Files[0].Warnings = []string{"warn\u009b[31m"}

	got := renderWith(t, config.FormatMarkdown, res, Options{All: true})

	assert.NotContains(t, got, "\u009b")
	assert.Contains(t, got, `\u009b`)
}

func TestConsoleEscapingLeavesTheJSONReportRaw(t *testing.T) {
	res := hostileRun()
	before := renderWith(t, config.FormatJSON, res, Options{All: true})

	renderWith(t, config.FormatConsole, res, Options{All: true, Explain: true})
	renderWith(t, config.FormatMarkdown, res, Options{All: true, Explain: true})

	assert.Equal(t, before, renderWith(t, config.FormatJSON, res, Options{All: true}))
	assert.Contains(t, res.Files[0].Path, "\x1b")
}
