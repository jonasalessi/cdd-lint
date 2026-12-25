package typescript

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// doubtsOf collects and resolves src as the only file of a project and
// returns the doubts it raises.
func doubtsOf(t *testing.T, path, src string) []analyze.Doubt {
	t.Helper()
	return resolveFile(t, path, src).Doubts
}

// resolveFile collects and resolves src as the only file of a project, in
// file mode.
func resolveFile(t *testing.T, path, src string) analyze.FileResult {
	t.Helper()
	a := NewAnalyzer(analyze.Options{Root: t.TempDir()})
	defer func() { require.NoError(t, a.(io.Closer).Close()) }()
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: path, Src: []byte(src), Full: true})
	require.NoError(t, err)
	result, err := a.Resolve(t.Context(), facts, analyze.ResolveContext{Mode: config.UnitFile})
	require.NoError(t, err)
	return result
}

func TestEveryDoubtNamesTheItemItWouldCountAs(t *testing.T) { // TC-L4
	src := `import { Ghost } from "./missing";
export function f(xs: number[][], cb: () => void) {
  xs.forEach(cb);
  for (const r of xs) { r.forEach(() => { while (false) {} }); }
  return Ghost;
}
`
	got := map[config.ConstructID]config.ItemID{}
	for _, d := range doubtsOf(t, "src/a.ts", src) {
		assert.Empty(t, d.Counted, "%s counts as nothing now", d.Construct)
		got[d.Construct] = d.Instead
	}
	assert.Equal(t, map[config.ConstructID]config.ItemID{
		config.ConstructUnresolvedImport: config.ItemContextualCoupling,
		config.ConstructFunctionArgument: config.ItemFunctionArgument,
		config.ConstructNestedLoop:       config.ItemNestedLoop,
	}, got)
}

func TestLogicalAssignmentRaisesNoDoubt(t *testing.T) { // TC-L4
	src := "export function f(o: { a?: boolean }, b: boolean) { o.a &&= b; o.a ||= b; }\n"
	assert.Empty(t, doubtsOf(t, "src/a.ts", src))
}
