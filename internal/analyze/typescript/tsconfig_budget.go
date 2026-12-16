package typescript

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/jonasalessi/cdd-lint/internal/regularfile"
)

// The bounds of what one tsconfig.json leads to through extends and
// references, itself included.
const (
	// maxDocuments bounds the configuration files read.
	maxDocuments = 256
	// maxChainBytes bounds the bytes of those files together: as much as
	// one file may hold.
	maxChainBytes = regularfile.MaxSize
	// maxPathsEntries bounds the paths entries kept from those files
	// together.
	maxPathsEntries = 10_000
)

// errOverBudget is the error of a file larger than the bytes the files
// read before it left.
var errOverBudget = fmt.Errorf("tsconfig files together %w", regularfile.ErrTooLarge)

// chainBudget is what is left of the bounds while one tsconfig.json is read.
type chainBudget struct {
	documents, bytes, paths int
}

func newChainBudget() chainBudget {
	return chainBudget{documents: maxDocuments, bytes: maxChainBytes, paths: maxPathsEntries}
}

// spent reports whether no other file may be read.
func (b *chainBudget) spent() bool {
	return b.documents == 0 || b.bytes == 0
}

// spendDocument spends one file. Callers check spent before they name one.
func (b *chainBudget) spendDocument() {
	b.documents--
}

// read returns the content of file and spends its bytes. A file larger
// than the bytes left is errOverBudget and spends nothing. A file that grows
// past them after fits looked at it spends all that is left, so the chain
// reads at most one file more than the budget.
func (b *chainBudget) read(file string) ([]byte, error) {
	if !b.fits(file) {
		return nil, overBudget(file)
	}
	data, err := regularfile.Read(file)
	if err != nil {
		return nil, err
	}
	b.bytes = max(b.bytes-len(data), 0)
	return data, nil
}

// fits reports whether file is no larger than the bytes left. A file that
// cannot be looked at fits, so that reading it says why.
func (b *chainBudget) fits(file string) bool {
	info, err := os.Stat(file)
	return err != nil || info.Size() <= int64(b.bytes)
}

// keepPaths spends n paths entries, and reports false when fewer are left.
func (b *chainBudget) keepPaths(n int) bool {
	if n > b.paths {
		return false
	}
	b.paths -= n
	return true
}

// overBudget is the error of a read of file that the budget refuses.
func overBudget(file string) error {
	return &fs.PathError{Op: "read", Path: file, Err: errOverBudget}
}
