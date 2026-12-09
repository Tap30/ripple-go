package ripple

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMutex(t *testing.T) {
	t.Run("should start unlocked", func(t *testing.T) {
		m := NewMutex()
		if m.IsLocked() {
			t.Fatal("expected unlocked")
		}
	})

	t.Run("should lock and unlock around a task", func(t *testing.T) {
		m := NewMutex()
		if err := m.RunAtomic(func() error {
			if !m.IsLocked() {
				t.Fatal("expected locked inside task")
			}
			return nil
		}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if m.IsLocked() {
			t.Fatal("expected unlocked after task")
		}
	})

	t.Run("should propagate task errors and still release", func(t *testing.T) {
		m := NewMutex()
		want := errFlushAborted
		if err := m.RunAtomic(func() error { return want }); err != want {
			t.Fatalf("expected %v, got %v", want, err)
		}
		if m.IsLocked() {
			t.Fatal("expected unlocked after error")
		}
	})

	t.Run("should serialize concurrent tasks", func(t *testing.T) {
		m := NewMutex()
		var active, maxActive int32
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = m.RunAtomic(func() error {
					current := atomic.AddInt32(&active, 1)
					for {
						observed := atomic.LoadInt32(&maxActive)
						if current <= observed || atomic.CompareAndSwapInt32(&maxActive, observed, current) {
							break
						}
					}
					time.Sleep(time.Millisecond)
					atomic.AddInt32(&active, -1)
					return nil
				})
			}()
		}
		wg.Wait()
		if maxActive != 1 {
			t.Fatalf("expected max concurrency 1, got %d", maxActive)
		}
	})

	t.Run("should reject waiters after Release", func(t *testing.T) {
		m := NewMutex()
		started := make(chan struct{})
		done := make(chan struct{})
		go func() {
			_ = m.RunAtomic(func() error {
				close(started)
				<-done
				return nil
			})
		}()
		<-started

		result := make(chan error, 1)
		go func() {
			result <- m.RunAtomic(func() error { return nil })
		}()

		m.Release()
		close(done)

		select {
		case err := <-result:
			if _, ok := err.(*MutexDisposedError); !ok {
				t.Fatalf("expected MutexDisposedError, got %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("waiter was not rejected")
		}
	})

	t.Run("should reject immediately when already disposed", func(t *testing.T) {
		m := NewMutex()
		m.Release()
		if err := m.RunAtomic(func() error { return nil }); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should be reusable after Reset", func(t *testing.T) {
		m := NewMutex()
		m.Release()
		m.Reset()
		if err := m.RunAtomic(func() error { return nil }); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("should report MutexDisposedError message", func(t *testing.T) {
		err := &MutexDisposedError{}
		if err.Error() != "Mutex has been disposed" {
			t.Fatalf("unexpected message %q", err.Error())
		}
	})
}
