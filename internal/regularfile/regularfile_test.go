package regularfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadReturnsTheContentOfARegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.ts")
	require.NoError(t, os.WriteFile(path, []byte("export const a = 1;\n"), 0o644))

	got, err := Read(path)

	require.NoError(t, err)
	assert.Equal(t, "export const a = 1;\n", string(got))
}

func TestReadOfAMissingFileWrapsNotExist(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), "gone.ts"))

	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestReadRefusesADirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := Read(dir)

	assert.ErrorIs(t, err, ErrNotRegular)
	assert.ErrorContains(t, err, dir)
}

func TestReadAcceptsAFileOfExactlyTheCap(t *testing.T) {
	path := sizedFile(t, MaxSize)

	got, err := Read(path)

	require.NoError(t, err)
	assert.Len(t, got, MaxSize)
}

func TestReadRefusesAFileOverTheCap(t *testing.T) {
	path := sizedFile(t, MaxSize+1)

	_, err := Read(path)

	assert.ErrorIs(t, err, ErrTooLarge)
	assert.ErrorContains(t, err, path)
}

func TestReadCappedRefusesMoreThanTheCap(t *testing.T) {
	path := sizedFile(t, MaxSize+1)

	_, err := readCapped(path)

	assert.ErrorIs(t, err, ErrTooLarge)
}

func TestReadUpToCapRefusesAFileThatGrewPastTheCap(t *testing.T) {
	f, err := os.Open(sizedFile(t, MaxSize+1))
	require.NoError(t, err)
	defer f.Close()

	_, err = readUpToCap(f)

	assert.ErrorIs(t, err, ErrTooLarge)
}

func TestReadCappedFailsForAFileThatIsGone(t *testing.T) {
	_, err := readCapped(filepath.Join(t.TempDir(), "gone.ts"))

	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// sizedFile makes a sparse file of size bytes and returns its path.
func sizedFile(t *testing.T, size int64) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "big.ts")
	require.NoError(t, os.WriteFile(path, nil, 0o644))
	require.NoError(t, os.Truncate(path, size))
	return path
}
