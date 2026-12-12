package ripple

import (
	"errors"
	"sync"
)

// ErrInvalidBufferCapacity is returned when a Buffer is created with capacity < 1.
var ErrInvalidBufferCapacity = errors.New("buffer capacity must be at least 1")

// Buffer is a fixed-capacity FIFO ring buffer.
// When full, Enqueue overwrites the oldest element.
type Buffer[T any] struct {
	mu       sync.Mutex
	items    []T
	head     int
	length   int
	capacity int
}

// NewBuffer creates a ring buffer with the given capacity.
func NewBuffer[T any](capacity int) (*Buffer[T], error) {
	if capacity < 1 {
		return nil, ErrInvalidBufferCapacity
	}
	return &Buffer[T]{
		items:    make([]T, capacity),
		capacity: capacity,
	}, nil
}

// Enqueue adds value to the end, evicting the oldest element when full.
func (b *Buffer[T]) Enqueue(value T) {
	b.mu.Lock()
	defer b.mu.Unlock()

	tail := (b.head + b.length) % b.capacity
	b.items[tail] = value

	if b.length == b.capacity {
		b.head = (b.head + 1) % b.capacity
	} else {
		b.length++
	}
}

// Dequeue removes and returns the oldest element.
func (b *Buffer[T]) Dequeue() (T, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	var zero T
	if b.length == 0 {
		return zero, false
	}

	value := b.items[b.head]
	b.items[b.head] = zero
	b.head = (b.head + 1) % b.capacity
	b.length--

	return value, true
}

// ToSlice returns all elements in FIFO order.
func (b *Buffer[T]) ToSlice() []T {
	b.mu.Lock()
	defer b.mu.Unlock()

	result := make([]T, 0, b.length)
	for i := 0; i < b.length; i++ {
		result = append(result, b.items[(b.head+i)%b.capacity])
	}
	return result
}

// FromSlice replaces the buffer contents. When items exceed capacity, the
// newest items are kept.
func (b *Buffer[T]) FromSlice(items []T) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.head = 0
	b.length = 0

	start := 0
	if len(items) > b.capacity {
		start = len(items) - b.capacity
	}
	for i := start; i < len(items); i++ {
		b.items[b.length] = items[i]
		b.length++
	}
}

// Clear removes all elements.
func (b *Buffer[T]) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.head = 0
	b.length = 0
}

// Size returns the number of elements.
func (b *Buffer[T]) Size() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.length
}

// IsEmpty reports whether the buffer has no elements.
func (b *Buffer[T]) IsEmpty() bool {
	return b.Size() == 0
}
