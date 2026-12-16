//go:build unix

package typescript

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

func TestTSConfigThatIsANamedPipeIsAnError(t *testing.T) {
	dir := t.TempDir()
	testenv.Fifo(t, filepath.Join(dir, tsconfigName))
	_, err := readTSConfig(dir)
	require.ErrorIs(t, err, regularfile.ErrNotRegular)
}

func TestTSConfigExtendsOfANamedPipeAddsNothing(t *testing.T) {
	dir := t.TempDir()
	testenv.Fifo(t, filepath.Join(dir, "base.json"))
	write(t, dir, tsconfigName, `{"extends": "./base.json", "compilerOptions": {"paths": {"@app/*": ["src/*"]}}}`)
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"@app/"}, cfg.aliasPrefixes())
}
