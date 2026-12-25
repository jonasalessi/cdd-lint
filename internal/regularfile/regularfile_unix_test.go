//go:build unix

package regularfile

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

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

	assert.ErrorIs(t, err, ErrNotRegular)
}

// testenv.Fifo cannot make this pipe: it fails a test that opens the pipe,
// and readCapped has to open it to see what it is.
func TestReadCappedRefusesANamedPipeSwappedInAfterTheCheck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.ts")
	require.NoError(t, syscall.Mkfifo(path, 0o644))
	result := make(chan error, 1)
	go func() {
		_, err := readCapped(path)
		result <- err
	}()

	select {
	case err := <-result:
		assert.ErrorIs(t, err, ErrNotRegular)
	case <-time.After(5 * time.Second):
		releaseReader(t, path)
		t.Fatal("readCapped blocked on a named pipe")
	}
}

func releaseReader(t *testing.T, path string) {
	t.Helper()
	writer, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
}

func TestReadPrefixRefusesANamedPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	testenv.Fifo(t, path)

	_, err := ReadPrefix(path, 64)

	assert.ErrorIs(t, err, ErrNotRegular)
}

func TestReadPrefixRefusesASymlinkToANamedPipe(t *testing.T) {
	dir := t.TempDir()
	pipe := filepath.Join(dir, "pipe")
	testenv.Fifo(t, pipe)
	link := filepath.Join(dir, "a.go")
	require.NoError(t, os.Symlink(pipe, link))

	_, err := ReadPrefix(link, 64)

	assert.ErrorIs(t, err, ErrNotRegular)
}

func TestReadPrefixFollowsASymlinkToAnOversizedRegularFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.go")
	require.NoError(t, os.WriteFile(target, []byte("package a\n"), 0o644))
	require.NoError(t, os.Truncate(target, MaxSize+1))
	link := filepath.Join(dir, "a.go")
	require.NoError(t, os.Symlink(target, link))

	got, err := ReadPrefix(link, 10)

	require.NoError(t, err)
	assert.Equal(t, "package a\n", string(got))
}

func TestReadPrefixOpenedRefusesANamedPipeSwappedInAfterTheCheck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	require.NoError(t, syscall.Mkfifo(path, 0o644))
	result := make(chan error, 1)
	go func() {
		_, err := readPrefixOpened(path, 64)
		result <- err
	}()

	select {
	case err := <-result:
		assert.ErrorIs(t, err, ErrNotRegular)
	case <-time.After(5 * time.Second):
		releaseReader(t, path)
		t.Fatal("readPrefixOpened blocked on a named pipe")
	}
}
