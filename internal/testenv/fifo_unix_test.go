//go:build unix

package testenv

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingTB is a testing.TB that keeps its failures and cleanups, so a
// test can check what Fifo reports.
type recordingTB struct {
	testing.TB
	failures []string
	cleanups []func()
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Cleanup(f func()) { r.cleanups = append(r.cleanups, f) }

func (r *recordingTB) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func (r *recordingTB) Fatalf(format string, args ...any) { r.Errorf(format, args...) }

// finish runs the cleanups, last registered first, as testing does.
func (r *recordingTB) finish() {
	for _, cleanup := range slices.Backward(r.cleanups) {
		cleanup()
	}
}

func TestFifoPassesWhenNothingReadsThePipe(t *testing.T) {
	rec := &recordingTB{TB: t}
	path := filepath.Join(t.TempDir(), "pipe")

	Fifo(rec, path)
	time.Sleep(3 * readerPoll)
	rec.finish()

	info, err := os.Lstat(path)
	require.NoError(t, err)
	assert.Equal(t, os.ModeNamedPipe, info.Mode().Type())
	assert.Empty(t, rec.failures)
}

func TestFifoReleasesAReaderAndFails(t *testing.T) {
	rec := &recordingTB{TB: t}
	path := filepath.Join(t.TempDir(), "pipe")
	Fifo(rec, path)

	data, err := os.ReadFile(path)
	rec.finish()

	require.NoError(t, err)
	assert.Empty(t, data)
	require.Len(t, rec.failures, 1)
	assert.Contains(t, rec.failures[0], "was opened for reading")
}

func TestFifoFailsWhenThePipeCannotBeMade(t *testing.T) {
	rec := &recordingTB{TB: t}

	Fifo(rec, filepath.Join(t.TempDir(), "missing", "pipe"))
	rec.finish()

	require.NotEmpty(t, rec.failures)
	assert.Contains(t, rec.failures[0], "mkfifo")
}
