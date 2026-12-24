package prompt

import "sync"

// lockedValue is a mutex-guarded huh.Accessor backed by ptr. huh evaluates
// DescriptionFunc and PlaceholderFunc in Bubble Tea command goroutines while
// the event loop writes the field through Set; routing both sides through
// lockedValue synchronizes the shared field while keeping ptr available for
// huh's event-loop binding checks.
type lockedValue[T any] struct {
	mu  sync.Mutex
	ptr *T
}

func newLockedValue[T any](ptr *T) *lockedValue[T] {
	return &lockedValue[T]{ptr: ptr}
}

func (v *lockedValue[T]) Get() T {
	v.mu.Lock()
	defer v.mu.Unlock()
	return *v.ptr
}

func (v *lockedValue[T]) Set(val T) {
	v.mu.Lock()
	defer v.mu.Unlock()
	*v.ptr = val
}
