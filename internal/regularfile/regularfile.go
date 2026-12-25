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
// wraps fs.ErrNotExist; anything but a regular file wraps ErrNotRegular; a
// file larger than MaxSize wraps ErrTooLarge. What path names is checked
// before it is opened, so a device is never opened, and again on the opened
// file, so a path replaced in between is never read.
func Read(path string) ([]byte, error) {
	if err := requireReadablePath(path); err != nil {
		return nil, err
	}
	return readCapped(path)
}

// ReadPrefix returns up to limit bytes of the regular file at path, without
// refusing a file larger than MaxSize. A missing file wraps fs.ErrNotExist;
// anything but a regular file wraps ErrNotRegular, checked before and after
// opening path.
func ReadPrefix(path string, limit int64) ([]byte, error) {
	if err := requireRegularPath(path); err != nil {
		return nil, err
	}
	return readPrefixOpened(path, limit)
}

func requireRegularPath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return requireRegular(path, info)
}

func requireRegular(path string, info fs.FileInfo) error {
	if !info.Mode().IsRegular() {
		return refused(path, ErrNotRegular)
	}
	return nil
}

func requireReadablePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return requireReadable(path, info)
}

// requireReadable refuses the file at path, described by info, unless it is
// a regular file of at most MaxSize bytes.
func requireReadable(path string, info fs.FileInfo) error {
	if err := requireRegular(path, info); err != nil {
		return err
	}
	if info.Size() > MaxSize {
		return refused(path, ErrTooLarge)
	}
	return nil
}

func readPrefixOpened(path string, limit int64) ([]byte, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := requireRegularFile(f); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(f, limit))
}

func requireRegularFile(f *os.File) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return requireRegular(f.Name(), info)
}

func readCapped(path string) ([]byte, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := requireReadableFile(f); err != nil {
		return nil, err
	}
	return readUpToCap(f)
}

func requireReadableFile(f *os.File) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return requireReadable(f.Name(), info)
}

// readUpToCap reads f, failing when it holds more than MaxSize bytes because
// it grew after its size was checked.
func readUpToCap(f *os.File) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSize {
		return nil, refused(f.Name(), ErrTooLarge)
	}
	return data, nil
}

// refused is the error of a read of path that reason refuses.
func refused(path string, reason error) error {
	return &fs.PathError{Op: "read", Path: path, Err: reason}
}
