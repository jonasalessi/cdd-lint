package typescript

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// newTestAnalyzer returns an analyzer of the project at root, closed when
// the test ends.
func newTestAnalyzer(t *testing.T, root string) analyze.Analyzer {
	t.Helper()
	a := NewAnalyzer(analyze.Options{Root: root})
	t.Cleanup(func() { require.NoError(t, a.(io.Closer).Close()) })
	return a
}

func TestAnalyzerOfAnUnreadableTSConfigMapsNoAliases(t *testing.T) {
	a := newTestAnalyzer(t, unreadableTSConfig(t))
	assert.Empty(t, a.(*analyzer).config.aliasPrefixes())
}

func TestAnalyzersOfOneRunShareTheTSConfigReadOnce(t *testing.T) {
	root := t.TempDir()
	write(t, root, tsconfigName, tsconfigWithAlias)
	newAnalyzer := NewRun(analyze.Options{Root: root})
	require.NoError(t, os.Remove(filepath.Join(root, tsconfigName)))

	a := newAnalyzer(analyze.Options{Root: root})
	t.Cleanup(func() { require.NoError(t, a.(io.Closer).Close()) })

	assert.Equal(t, []string{"@app/"}, a.(*analyzer).config.aliasPrefixes())
}

func TestCollectRejectsAnExtensionWithoutAGrammar(t *testing.T) {
	a := newTestAnalyzer(t, t.TempDir())
	_, err := a.Collect(t.Context(), analyze.CollectInput{Path: "src/a.js", Src: []byte("x;")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `".js"`)
}

func TestCollectOfACanceledRunNamesTheFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	a := newTestAnalyzer(t, t.TempDir())
	_, err := a.Collect(ctx, analyze.CollectInput{Path: "src/a.ts", Src: []byte("x;")})
	require.ErrorIs(t, err, context.Canceled)
	assert.Contains(t, err.Error(), "src/a.ts")
}

func TestResolveStopsOnceItsContextEnds(t *testing.T) {
	a := newTestAnalyzer(t, t.TempDir())
	src := "import { Order } from \"./barrel\";\nexport class Invoice { order?: Order }\n"
	facts, err := a.Collect(t.Context(), analyze.CollectInput{Path: "src/a.ts", Src: []byte(src), Full: true})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := a.Resolve(ctx, facts, analyze.ResolveContext{Mode: config.UnitType})

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got.Units, "a resolve cut short reports nothing")
}
