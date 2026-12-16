// Package regularfile reads the files a run takes from the project under
// analysis. It reads only a regular file, through any symlink, and only up
// to MaxSize bytes, so a device, a named pipe or an oversized file never
// stalls a run or fills its memory.
package regularfile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// MaxSize is the largest file Read accepts, far above any hand-written
// source file or configuration.
const MaxSize = 16 << 20

var (
	// ErrNotRegular is the error of a path that is a directory, a device,
	// a named pipe or a socket.
	ErrNotRegular = errors.New("not a regular file")
	// ErrTooLarge is the error of a file larger than MaxSize.
	ErrTooLarge = fmt.Errorf("larger than %d MiB", MaxSize>>20)
)

// Read returns the content of the regular file at path. A missing file
// wraps fs.ErrNotExist; anything but a regular file wraps ErrNotRegular and
// is never opened; a file larger than MaxSize wraps ErrTooLarge.
func Read(path string) ([]byte, error) {
	if err := requireReadable(path); err != nil {
		return nil, err
	}
	return readCapped(path)
}

// requireReadable refuses path unless it is a regular file of at most
// MaxSize bytes.
func requireReadable(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return refused(path, ErrNotRegular)
	}
	if info.Size() > MaxSize {
		return refused(path, ErrTooLarge)
	}
	return nil
}

// readCapped reads path, failing when it holds more than MaxSize bytes
// because it grew after requireReadable looked at it.
func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSize {
		return nil, refused(path, ErrTooLarge)
	}
	return data, nil
}

// refused is the error of a read of path that reason refuses.
func refused(path string, reason error) error {
	return &fs.PathError{Op: "read", Path: path, Err: reason}
}
