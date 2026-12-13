package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestDecoratorsAreSightedAndNeverCovered(t *testing.T) {
	r := measure(
		t,
		config.UnitFile,
		map[string]string{"src/a.ts": "function log(_: unknown) {}\n@log\nexport class A { @log x = 1; }\n"},
	)
	entry, ok := r.uncovered(config.ConstructDecorator)
	require.True(t, ok)
	assert.Equal(t, analyze.ReasonNotCovered, entry.Reason)
	assert.Equal(t, 2, entry.Count)
	assert.Equal(t, "src/a.ts", entry.Example.Path)
	assert.Equal(t, 2, entry.Example.Line)
}

func TestCoveredConstructsAreNotListed(t *testing.T) {
	r := measure(t, config.UnitFile, map[string]string{
		"src/a.ts": "export function f(xs: number[], o?: { a: number }) {\n" +
			"  try { return xs.map((x) => x + (o?.a ?? 0)); } catch { throw new Error(); }\n}\n",
	})
	assert.Empty(t, r.result.Uncovered)
}
