//go:build unix

package regularfile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

func TestReadRefusesANamedPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.ts")
	testenv.Fifo(t, path)

	_, err := Read(path)

	assert.ErrorIs(t, err, ErrNotRegular)
}

func TestReadRefusesASymlinkToANamedPipe(t *testing.T) {
	dir := t.TempDir()
	pipe := filepath.Join(dir, "pipe")
	testenv.Fifo(t, pipe)
	link := filepath.Join(dir, "a.ts")
	require.NoError(t, os.Symlink(pipe, link))

	_, err := Read(link)

	assert.ErrorIs(t, err, ErrNotRegular)
}

func TestReadFollowsASymlinkToARegularFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.ts")
	require.NoError(t, os.WriteFile(target, []byte("export {};\n"), 0o644))
	link := filepath.Join(dir, "a.ts")
	require.NoError(t, os.Symlink(target, link))

	got, err := Read(link)

	require.NoError(t, err)
	assert.Equal(t, "export {};\n", string(got))
}

func TestReadCappedFailsForADirectory(t *testing.T) {
	_, err := readCapped(t.TempDir())

	assert.Error(t, err)
}
