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

func TestClassExpressionIsSightedAtItsKeyword(t *testing.T) {
	res := resolveFile(t, "src/a.ts", "export const make = () =>\n  class extends Error {};\n")
	var at []analyze.Sighting
	for _, s := range res.Sightings {
		if s.Construct == config.ConstructAnonymousClass {
			at = append(at, s)
		}
	}
	require.Len(t, at, 1)
	assert.Equal(t, [2]int{2, 3}, [2]int{at[0].Line, at[0].Col})
}
