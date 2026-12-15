package detect

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// pastDeadline is a context whose deadline has passed while its timer has
// not fired yet, so its Err still reports nothing.
type pastDeadline struct{ context.Context }

func (pastDeadline) Deadline() (time.Time, bool) {
	return time.Now().Add(-time.Millisecond), true
}

func TestStoppedOnceTheDeadlinePassesBeforeTheTimerFires(t *testing.T) {
	ctx := pastDeadline{context.Background()}

	assert.ErrorIs(t, stopped(ctx), context.DeadlineExceeded)
}

func TestStoppedOnceTheTimerFires(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Millisecond))
	defer cancel()

	assert.ErrorIs(t, stopped(ctx), context.DeadlineExceeded)
}

func TestNotStoppedBeforeTheDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	assert.NoError(t, stopped(ctx))
}
