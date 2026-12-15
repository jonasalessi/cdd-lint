package detect

import (
	"context"
	"time"
)

// stopped returns why the scan must stop: the context's error, or
// context.DeadlineExceeded once its deadline has passed, even before the
// context's timer has fired.
func stopped(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}
