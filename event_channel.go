package twelvedata

import (
	"context"
	"sync"
)

// EventChannel is a thread-safe event channel that can be closed more than once.
type EventChannel[T any] struct {
	ch     chan T
	closed chan struct{}
	once   sync.Once
}

// NewEventChannel creates a new generic event channel with the specified buffer size.
func NewEventChannel[T any](size int) *EventChannel[T] {
	return &EventChannel[T]{
		ch:     make(chan T, size),
		closed: make(chan struct{}),
	}
}

// Send sends an event without blocking and reports whether it was sent.
func (ec *EventChannel[T]) Send(ctx context.Context, event T) bool {
	select {
	case <-ctx.Done():
		return false
	case <-ec.closed:
		return false
	case ec.ch <- event:
		return true
	default:
		// Channel is full, drop the event
		return false
	}
}

// Channel returns the event channel. It is closed when the EventChannel is closed.
func (ec *EventChannel[T]) Channel() <-chan T {
	return ec.ch
}

// Close closes the event channel. It can be called multiple times.
func (ec *EventChannel[T]) Close() {
	ec.once.Do(func() {
		close(ec.closed)
		close(ec.ch)
	})
}

// IsClosed returns true if the channel has been closed.
func (ec *EventChannel[T]) IsClosed() bool {
	select {
	case <-ec.closed:
		return true
	default:
		return false
	}
}
