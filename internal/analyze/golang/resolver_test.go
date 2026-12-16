package golang

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// aliasSource declares a type defined from another type of the file.
const aliasSource = "package m\n\ntype Alias Target\n\ntype Target struct{}\n"

// endedContext is a context whose run has already ended.
func endedContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestResolveStopsOnceItsContextEnds(t *testing.T) {
	a := NewAnalyzer(analyze.Options{Root: writeProject(t, map[string]string{})})
	in := analyze.CollectInput{Path: "a.go", Src: []byte(aliasSource), Full: true}
	facts, err := a.Collect(t.Context(), in)
	require.NoError(t, err)

	got, err := a.Resolve(endedContext(t), facts, analyze.ResolveContext{Mode: config.UnitFile})

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got.Units, "a resolve cut short reports nothing")
}
