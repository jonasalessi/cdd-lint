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
	return readChecked(path, requireReadable, readUpToCap)
}

// ReadPrefix returns up to limit bytes of the regular file at path, without
// refusing a file larger than MaxSize. A missing file wraps fs.ErrNotExist;
// anything but a regular file wraps ErrNotRegular, checked before and after
// opening path.
func ReadPrefix(path string, limit int64) ([]byte, error) {
	return readChecked(path, requireRegular, prefixReader(limit))
}

func readChecked(
	path string,
	check func(string, fs.FileInfo) error,
	read func(*os.File) ([]byte, error),
) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if err := check(path, info); err != nil {
		return nil, err
	}
	return openAndRead(path, check, read)
}

func openAndRead(
	path string,
	check func(string, fs.FileInfo) error,
	read func(*os.File) ([]byte, error),
) ([]byte, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if err := check(f.Name(), info); err != nil {
		return nil, err
	}
	return read(f)
}

func requireRegular(path string, info fs.FileInfo) error {
	if !info.Mode().IsRegular() {
		return refused(path, ErrNotRegular)
	}
	return nil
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

func prefixReader(limit int64) func(*os.File) ([]byte, error) {
	return func(f *os.File) ([]byte, error) {
		return io.ReadAll(io.LimitReader(f, limit))
	}
}

func readPrefixOpened(path string, limit int64) ([]byte, error) {
	return openAndRead(path, requireRegular, prefixReader(limit))
}

func readCapped(path string) ([]byte, error) {
	return openAndRead(path, requireReadable, readUpToCap)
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
