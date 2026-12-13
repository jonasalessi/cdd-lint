package detect

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStoppedOnceTheDeadlinePassesBeforeTheTimerFires(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Millisecond))
	defer cancel()

	assert.ErrorIs(t, stopped(ctx), context.DeadlineExceeded)
}

func TestNotStoppedBeforeTheDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	assert.NoError(t, stopped(ctx))
}
