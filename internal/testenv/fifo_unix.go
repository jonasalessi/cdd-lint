//go:build unix

package testenv

import (
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// readerPoll is how often Fifo looks for a reader waiting on the pipe.
const readerPoll = 10 * time.Millisecond

// Fifo makes a named pipe at path and fails t if anything opens it for
// reading. A reader that does is let go at once with an empty read, so
// code that should have refused the pipe fails the test instead of
// waiting forever for a writer.
func Fifo(t testing.TB, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatalf("mkfifo %s: %v", path, err)
	}
	opened := &atomic.Bool{}
	t.Cleanup(func() {
		if opened.Load() {
			t.Errorf("%s was opened for reading", path)
		}
	})
	releaseReaders(t, path, opened)
}

// releaseReaders lets go of every reader of the pipe at path until t
// ends, and records in opened that there was one.
func releaseReaders(t testing.TB, path string, opened *atomic.Bool) {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(readerPoll)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if releaseReader(path) {
					opened.Store(true)
				}
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })
}

// releaseReader opens the pipe at path for writing and closes it, which
// ends the read of a reader waiting on it. It reports whether there was
// one: without a reader the open fails at once.
func releaseReader(path string) bool {
	f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
