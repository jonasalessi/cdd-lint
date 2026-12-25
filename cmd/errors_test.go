package cmd

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
)

// assertCataloged checks that err is one occurrence of def.
func assertCataloged(t *testing.T, def clierror.Def, err error) {
	t.Helper()
	known, ok := errors.AsType[*clierror.Error](err)
	require.True(t, ok, "not a cataloged error: %v", err)
	assert.Equal(t, def, known.Def)
}
