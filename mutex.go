package ripple

import "sync"

// MutexDisposedError is returned when acquiring a disposed Mutex.
type MutexDisposedError struct{}

func (e *MutexDisposedError) Error() string {
	return "Mutex has been disposed"
}

// Mutex ensures a task runs exclusively.
//
// Unlike sync.Mutex, it can be released and reused after disposal, and it
// rejects waiting callers with MutexDisposedError when released.
type Mutex struct {
	mu       sync.Mutex
	cond     *sync.Cond
	locked   bool
	disposed bool
}

// NewMutex creates an unlocked Mutex.
func NewMutex() *Mutex {
	m := &Mutex{}
	m.cond = sync.NewCond(&m.mu)
	return m
}

// IsLocked reports whether the Mutex is currently held.
func (m *Mutex) IsLocked() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.locked
}

func (m *Mutex) acquire() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for m.locked && !m.disposed {
		m.cond.Wait()
	}
	if m.disposed {
		return &MutexDisposedError{}
	}
	m.locked = true
	return nil
}

func (m *Mutex) releaseLock() {
	m.mu.Lock()
	m.locked = false
	m.cond.Signal()
	m.mu.Unlock()
}

// RunAtomic runs task while holding the Mutex, releasing it afterwards.
func (m *Mutex) RunAtomic(task func() error) error {
	if err := m.acquire(); err != nil {
		return err
	}
	defer m.releaseLock()
	return task()
}

// Release force-unlocks the Mutex, rejects waiting callers and marks it disposed.
func (m *Mutex) Release() {
	m.mu.Lock()
	m.disposed = true
	m.locked = false
	m.cond.Broadcast()
	m.mu.Unlock()
}

// Reset returns the Mutex to its initial, reusable state.
func (m *Mutex) Reset() {
	m.mu.Lock()
	m.disposed = false
	m.locked = false
	m.cond.Broadcast()
	m.mu.Unlock()
}
