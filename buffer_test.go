package ripple

import (
	"reflect"
	"testing"
)

func TestBuffer(t *testing.T) {
	t.Run("should reject capacity below 1", func(t *testing.T) {
		if _, err := NewBuffer[int](0); err != ErrInvalidBufferCapacity {
			t.Fatalf("expected ErrInvalidBufferCapacity, got %v", err)
		}
	})

	t.Run("should enqueue and dequeue in FIFO order", func(t *testing.T) {
		b, _ := NewBuffer[int](3)
		b.Enqueue(1)
		b.Enqueue(2)
		b.Enqueue(3)

		for _, want := range []int{1, 2, 3} {
			got, ok := b.Dequeue()
			if !ok || got != want {
				t.Fatalf("expected %d, got %d (ok=%v)", want, got, ok)
			}
		}
	})

	t.Run("should return false when dequeuing empty", func(t *testing.T) {
		b, _ := NewBuffer[int](1)
		if _, ok := b.Dequeue(); ok {
			t.Fatal("expected false")
		}
	})

	t.Run("should evict the oldest element when full", func(t *testing.T) {
		b, _ := NewBuffer[int](2)
		b.Enqueue(1)
		b.Enqueue(2)
		b.Enqueue(3)
		if got := b.ToSlice(); !reflect.DeepEqual(got, []int{2, 3}) {
			t.Fatalf("expected [2 3], got %v", got)
		}
	})

	t.Run("should report size and emptiness", func(t *testing.T) {
		b, _ := NewBuffer[int](2)
		if !b.IsEmpty() || b.Size() != 0 {
			t.Fatal("expected empty")
		}
		b.Enqueue(1)
		if b.IsEmpty() || b.Size() != 1 {
			t.Fatal("expected size 1")
		}
	})

	t.Run("should replace contents from a slice", func(t *testing.T) {
		b, _ := NewBuffer[int](3)
		b.Enqueue(99)
		b.FromSlice([]int{1, 2})
		if got := b.ToSlice(); !reflect.DeepEqual(got, []int{1, 2}) {
			t.Fatalf("unexpected contents %v", got)
		}
	})

	t.Run("should keep the newest items when the slice exceeds capacity", func(t *testing.T) {
		b, _ := NewBuffer[int](2)
		b.FromSlice([]int{1, 2, 3, 4})
		if got := b.ToSlice(); !reflect.DeepEqual(got, []int{3, 4}) {
			t.Fatalf("unexpected contents %v", got)
		}
	})

	t.Run("should clear all elements", func(t *testing.T) {
		b, _ := NewBuffer[int](2)
		b.Enqueue(1)
		b.Clear()
		if !b.IsEmpty() {
			t.Fatal("expected empty")
		}
	})

	t.Run("should handle wrap-around correctly", func(t *testing.T) {
		b, _ := NewBuffer[int](3)
		b.Enqueue(1)
		b.Enqueue(2)
		b.Enqueue(3)
		_, _ = b.Dequeue()
		b.Enqueue(4)
		b.Enqueue(5)
		if got := b.ToSlice(); !reflect.DeepEqual(got, []int{3, 4, 5}) {
			t.Fatalf("unexpected contents %v", got)
		}
	})
}
