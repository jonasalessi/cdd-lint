//go:build unix

package regularfile

import (
	"os"
	"syscall"
)

// open opens path for reading without waiting for the writer of a named
// pipe.
func open(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
