package report

import (
	"fmt"
	"io"
)

// printer writes a report linearly and remembers the first failure, so a
// renderer checks for an error once instead of after every line.
type printer struct {
	w   io.Writer
	err error
}

// printf writes one formatted chunk unless an earlier write already failed.
func (p *printer) printf(format string, args ...any) {
	if p.err != nil {
		return
	}
	_, p.err = fmt.Fprintf(p.w, format, args...)
}
