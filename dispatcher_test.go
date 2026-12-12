package ripple

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func newTestDispatcher(t *testing.T, http HTTPAdapter, storage StorageAdapter, mutate func(*DispatcherConfig)) *Dispatcher {
	t.Helper()
	config := DispatcherConfig{
		APIKey:         "key",
		APIKeyHeader:   "X-API-Key",
		Endpoint:       "https://api.example.com/events",
		FlushInterval:  time.Hour,
		MaxBatchSize:   10,
		MaxPayloadSize: DefaultMaxPayloadSize,
		MaxRetries:     2,
		MinDelay:       time.Microsecond,
		MaxDelay:       time.Microsecond,
		BackoffFactor:  DefaultBackoffFactor,
		MaxBufferSize:  100,
		Logger:         &fakeLogger{},
	}
	if mutate != nil {
		mutate(&config)
	}
	d, err := NewDispatcher(config, http, storage)
	if err != nil {
		t.Fatalf("NewDispatcher: %v", err)
	}
	return d
}

func eventNames(events []Event) []string {
	names := make([]string, 0, len(events))
	for i := range events {
		names = append(names, events[i].EventID)
	}
	return names
}

func TestNewDispatcher(t *testing.T) {
	t.Run("should create a dispatcher", func(t *testing.T) {
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{}, nil)
		t.Cleanup(d.Dispose)
		if d.buffer.Size() != 0 {
			t.Fatal("expected empty buffer")
		}
	})

	t.Run("should reject maxBufferSize below batch size", func(t *testing.T) {
		config := DispatcherConfig{MaxBufferSize: 1, MaxBatchSize: 2, MaxPayloadSize: 1, MaxRetries: 0, Logger: &fakeLogger{}}
		if _, err := NewDispatcher(config, &fakeHTTP{}, &fakeStorage{}); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestDispatcherEnqueue(t *testing.T) {
	t.Run("should persist the buffer", func(t *testing.T) {
		storage := &fakeStorage{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, nil)
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))

		_, saves, _, _, _ := storage.counts()
		if saves != 1 {
			t.Fatalf("expected 1 save, got %d", saves)
		}
		if got := storage.events; len(got) != 1 || got[0].EventID != "e1" {
			t.Fatalf("unexpected saved events %v", got)
		}
	})

	t.Run("should call onEnqueue with the buffer size", func(t *testing.T) {
		var sizes []int
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{}, func(c *DispatcherConfig) {
			c.Hooks = safeHooks(TelemetryHooks{OnEnqueue: func(info EnqueueInfo) { sizes = append(sizes, info.BufferSize) }})
		})
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		d.Enqueue(makeEvent("e2", time.Now().UnixMilli()))

		if !reflect.DeepEqual(sizes, []int{1, 2}) {
			t.Fatalf("unexpected sizes %v", sizes)
		}
	})

	t.Run("should auto-flush when the batch size is reached", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxBatchSize = 2 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		if http.calls() != 0 {
			t.Fatal("should not flush before the threshold")
		}
		d.Enqueue(makeEvent("e2", time.Now().UnixMilli()))
		if http.calls() != 1 {
			t.Fatalf("expected 1 send, got %d", http.calls())
		}
	})

	t.Run("should schedule a one-shot flush", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.FlushInterval = 10 * time.Millisecond })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		waitFor(t, time.Second, func() bool { return http.calls() == 1 })

		d.Enqueue(makeEvent("e2", time.Now().UnixMilli()))
		waitFor(t, time.Second, func() bool { return http.calls() == 2 })
	})

	t.Run("should drop events when disposed", func(t *testing.T) {
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{}, nil)
		d.Dispose()
		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		if d.buffer.Size() != 0 {
			t.Fatal("expected no events after dispose")
		}
	})
}

func TestDispatcherFlush(t *testing.T) {
	t.Run("should do nothing when empty", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, nil)
		defer d.Dispose()
		if err := d.Flush(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if http.calls() != 0 {
			t.Fatal("expected no send")
		}
	})

	t.Run("should send events in FIFO order", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, nil)
		defer d.Dispose()

		for _, id := range []string{"e1", "e2", "e3"} {
			d.Enqueue(makeEvent(id, time.Now().UnixMilli()))
		}
		_ = d.Flush()

		if got := eventNames(http.sentEvents()); !reflect.DeepEqual(got, []string{"e1", "e2", "e3"}) {
			t.Fatalf("unexpected order %v", got)
		}
	})

	t.Run("should split events into batches by count", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxBatchSize = 2 })
		defer d.Dispose()

		for _, id := range []string{"e1", "e2", "e3"} {
			d.Enqueue(makeEvent(id, time.Now().UnixMilli()))
		}
		_ = d.Flush()

		// e1..e2 auto-flush, e3 flushes manually.
		if got := eventNames(http.sentEvents()); !reflect.DeepEqual(got, []string{"e1", "e2", "e3"}) {
			t.Fatalf("unexpected order %v", got)
		}
	})

	t.Run("should split events by payload size", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxBatchSize = 10
			c.MaxPayloadSize = serializedSize(makeEvent("e1", 0)) + 10
		})
		defer d.Dispose()

		for _, id := range []string{"e1", "e2", "e3"} {
			d.Enqueue(makeEvent(id, 0))
		}
		_ = d.Flush()

		if http.calls() < 2 {
			t.Fatalf("expected multiple batches, got %d", http.calls())
		}
	})

	t.Run("should drop expired events and report the drop", func(t *testing.T) {
		http := &fakeHTTP{}
		drops := []DropInfo{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.EventTTL = 10 * time.Millisecond
			c.Hooks = safeHooks(TelemetryHooks{OnDrop: func(info DropInfo) { drops = append(drops, info) }})
		})
		defer d.Dispose()

		old := time.Now().Add(-time.Hour).UnixMilli()
		d.Enqueue(makeEvent("old", old))
		d.Enqueue(makeEvent("new", time.Now().UnixMilli()))
		_ = d.Flush()

		if got := eventNames(http.sentEvents()); !reflect.DeepEqual(got, []string{"new"}) {
			t.Fatalf("unexpected events %v", got)
		}
		if len(drops) != 1 || drops[0].Reason != DropReasonExpired || drops[0].EventCount != 1 {
			t.Fatalf("unexpected drops %v", drops)
		}
	})

	t.Run("should report onFlush for the trailing batch", func(t *testing.T) {
		var infos []FlushInfo
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{}, func(c *DispatcherConfig) {
			c.Hooks = safeHooks(TelemetryHooks{OnFlush: func(info FlushInfo) { infos = append(infos, info) }})
		})
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if len(infos) != 1 || infos[0].EventCount != 1 || infos[0].BatchCount != 1 {
			t.Fatalf("unexpected flush info %v", infos)
		}
	})

	t.Run("should serialize concurrent flushes without losing events", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxBatchSize = 100
			c.MaxBufferSize = 100
		})
		defer d.Dispose()

		for i := 0; i < 50; i++ {
			d.Enqueue(makeEvent(eventID(i), time.Now().UnixMilli()))
		}

		var wg sync.WaitGroup
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = d.Flush()
			}()
		}
		wg.Wait()

		if got := len(http.sentEvents()); got != 50 {
			t.Fatalf("expected 50 events sent, got %d", got)
		}
	})

	t.Run("should evict oldest events at capacity when restoring", func(t *testing.T) {
		storage := &fakeStorage{events: []Event{
			makeEvent("e1", 1), makeEvent("e2", 2), makeEvent("e3", 3),
		}}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, func(c *DispatcherConfig) {
			c.MaxBatchSize = 2
			c.MaxBufferSize = 2
			c.FlushInterval = time.Hour
		})
		defer d.Dispose()

		if err := d.Restore(); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if got := eventNames(d.buffer.ToSlice()); !reflect.DeepEqual(got, []string{"e2", "e3"}) {
			t.Fatalf("unexpected buffer %v", got)
		}
	})
}

func eventID(i int) string {
	return "e" + string(rune('a'+i%26)) + string(rune('0'+i/26))
}

func TestDispatcherResponses(t *testing.T) {
	t.Run("should persist the buffer on 2xx and report success", func(t *testing.T) {
		storage := &fakeStorage{}
		var success []SendSuccessInfo
		d := newTestDispatcher(t, &fakeHTTP{statuses: []int{200}}, storage, func(c *DispatcherConfig) {
			c.Hooks = safeHooks(TelemetryHooks{OnSendSuccess: func(info SendSuccessInfo) { success = append(success, info) }})
		})
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if len(success) != 1 || success[0].BatchSize != 1 || success[0].Status != 200 {
			t.Fatalf("unexpected success info %v", success)
		}
		if got := storage.events; len(got) != 0 {
			t.Fatalf("expected cleared storage, got %v", got)
		}
	})

	t.Run("should drop events on 4xx without retry", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{422}}
		var drops []DropInfo
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxRetries = 3
			c.Hooks = safeHooks(TelemetryHooks{OnDrop: func(info DropInfo) { drops = append(drops, info) }})
		})
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 1 {
			t.Fatalf("expected one attempt, got %d", http.calls())
		}
		if len(drops) != 1 || drops[0].Reason != DropReasonClientError {
			t.Fatalf("unexpected drops %v", drops)
		}
	})

	t.Run("should drop events on 429 without retry", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{429}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 3 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 1 {
			t.Fatalf("expected one attempt, got %d", http.calls())
		}
		if d.buffer.Size() != 0 {
			t.Fatalf("expected dropped events, buffer has %d", d.buffer.Size())
		}
	})

	t.Run("should drop events on unexpected status", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{302}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 3 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 1 {
			t.Fatalf("expected one attempt, got %d", http.calls())
		}
	})

	t.Run("should retry 5xx and requeue in order after max attempts", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{500, 500, 500}}
		storage := &fakeStorage{}
		var retries []RetryInfo
		var failures []SendFailureInfo
		d := newTestDispatcher(t, http, storage, func(c *DispatcherConfig) {
			c.MaxRetries = 2
			c.Hooks = safeHooks(TelemetryHooks{
				OnRetry:       func(info RetryInfo) { retries = append(retries, info) },
				OnSendFailure: func(info SendFailureInfo) { failures = append(failures, info) },
			})
		})
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		// 1 initial + 2 retries
		if http.calls() != 3 {
			t.Fatalf("expected 3 attempts, got %d", http.calls())
		}
		if len(retries) != 2 {
			t.Fatalf("expected 2 retry hooks, got %v", retries)
		}
		if len(failures) != 1 || failures[0].Attempt != 2 {
			t.Fatalf("unexpected failures %v", failures)
		}
		if got := eventNames(d.buffer.ToSlice()); !reflect.DeepEqual(got, []string{"e1"}) {
			t.Fatalf("expected requeued event, got %v", got)
		}
		if len(storage.events) != 1 {
			t.Fatalf("expected persisted event, got %v", storage.events)
		}
	})

	t.Run("should recover when a retry eventually succeeds", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{500, 200}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 2 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 2 {
			t.Fatalf("expected 2 attempts, got %d", http.calls())
		}
		if d.buffer.Size() != 0 {
			t.Fatal("expected empty buffer")
		}
	})

	t.Run("should retry network errors and requeue after max attempts", func(t *testing.T) {
		http := &fakeHTTP{errs: []error{errors.New("boom"), errors.New("boom"), errors.New("boom")}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 2 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 3 {
			t.Fatalf("expected 3 attempts, got %d", http.calls())
		}
		if d.buffer.Size() != 1 {
			t.Fatalf("expected requeued event, got %d", d.buffer.Size())
		}
	})

	t.Run("should honor a zero maxAttempts", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{500}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 0 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 1 {
			t.Fatalf("expected one attempt, got %d", http.calls())
		}
	})

	t.Run("should stop retrying after dispose", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{500, 500, 500}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxRetries = 5
			c.MinDelay = time.Second
			c.MaxDelay = time.Second
		})

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		go func() { _ = d.Flush() }()
		waitFor(t, time.Second, func() bool { return http.calls() >= 1 })
		d.Dispose()
		time.Sleep(50 * time.Millisecond)

		if http.calls() != 1 {
			t.Fatalf("expected retries to stop, got %d attempts", http.calls())
		}
	})

	t.Run("should requeue the failed batch plus remaining events", func(t *testing.T) {
		http := &fakeHTTP{statuses: []int{200, 500, 500, 500}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxBatchSize = 2
			c.MaxBufferSize = 10
			c.MaxRetries = 0
		})
		defer d.Dispose()

		for _, id := range []string{"e1", "e2", "e3", "e4", "e5"} {
			d.Enqueue(makeEvent(id, time.Now().UnixMilli()))
		}
		_ = d.Flush()

		if got := eventNames(d.buffer.ToSlice()); !reflect.DeepEqual(got, []string{"e3", "e4", "e5"}) {
			t.Fatalf("unexpected requeued buffer %v", got)
		}
	})
}

func TestDispatcherStorage(t *testing.T) {
	t.Run("should log a warning on storage quota errors", func(t *testing.T) {
		storage := &fakeStorage{saveErr: &StorageQuotaExceededError{Saved: 1, Dropped: 2}}
		logger := &fakeLogger{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, func(c *DispatcherConfig) { c.Logger = logger })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))

		if logger.warnCount() != 1 {
			t.Fatalf("expected one warning, got %v", logger.warnings)
		}
		if logger.errorCount() != 0 {
			t.Fatalf("unexpected errors %v", logger.errs)
		}
	})

	t.Run("should log an error on other storage failures", func(t *testing.T) {
		storage := &fakeStorage{saveErr: errors.New("disk")}
		logger := &fakeLogger{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, func(c *DispatcherConfig) { c.Logger = logger })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))

		if logger.errorCount() != 1 {
			t.Fatalf("expected one error, got %v", logger.errs)
		}
	})

	t.Run("should ignore storage errors after the mutex is released", func(t *testing.T) {
		storage := &fakeStorage{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, nil)
		d.Dispose()
		d.persistBuffer()
	})
}

func TestDispatcherRestore(t *testing.T) {
	t.Run("should restore persisted events", func(t *testing.T) {
		storage := &fakeStorage{events: []Event{makeEvent("e1", time.Now().UnixMilli())}}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, nil)
		defer d.Dispose()

		if err := d.Restore(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := eventNames(d.buffer.ToSlice()); !reflect.DeepEqual(got, []string{"e1"}) {
			t.Fatalf("unexpected buffer %v", got)
		}
	})

	t.Run("should log and return load errors", func(t *testing.T) {
		loadErr := errors.New("load")
		storage := &fakeStorage{loadErr: loadErr}
		logger := &fakeLogger{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, func(c *DispatcherConfig) { c.Logger = logger })
		defer d.Dispose()

		if err := d.Restore(); !errors.Is(err, loadErr) {
			t.Fatalf("expected load error, got %v", err)
		}
		if logger.errorCount() != 1 {
			t.Fatalf("expected one error, got %v", logger.errs)
		}
	})

	t.Run("should re-enable a disposed dispatcher", func(t *testing.T) {
		storage := &fakeStorage{}
		d := newTestDispatcher(t, &fakeHTTP{}, storage, nil)
		d.Dispose()
		if err := d.Restore(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		if d.buffer.Size() != 1 {
			t.Fatal("expected enqueue to work after restore")
		}
		d.Dispose()
	})
}

func TestDispatcherDispose(t *testing.T) {
	t.Run("should close storage, clear the buffer and stop the timer", func(t *testing.T) {
		http := &fakeHTTP{}
		storage := &fakeStorage{}
		d := newTestDispatcher(t, http, storage, func(c *DispatcherConfig) { c.FlushInterval = 10 * time.Millisecond })

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		d.Dispose()

		if d.buffer.Size() != 0 {
			t.Fatal("expected empty buffer")
		}
		_, _, _, _, closes := storage.counts()
		if closes != 1 {
			t.Fatalf("expected storage close, got %d", closes)
		}
		time.Sleep(30 * time.Millisecond)
		if http.calls() != 0 {
			t.Fatal("expected timer to be cancelled")
		}
	})

	t.Run("should log storage close errors", func(t *testing.T) {
		logger := &fakeLogger{}
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{closeErr: errors.New("close")}, func(c *DispatcherConfig) { c.Logger = logger })
		d.Dispose()
		if logger.errorCount() != 1 {
			t.Fatalf("expected one error, got %v", logger.errs)
		}
	})
}

func TestDispatcherEdgeCases(t *testing.T) {
	t.Run("should reject a zero buffer capacity", func(t *testing.T) {
		config := DispatcherConfig{MaxBufferSize: 0, MaxBatchSize: 0, MaxPayloadSize: 1, Logger: &fakeLogger{}}
		if _, err := NewDispatcher(config, &fakeHTTP{}, &fakeStorage{}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should treat unmarshalable events as zero size", func(t *testing.T) {
		http := &fakeHTTP{}
		d := newTestDispatcher(t, http, &fakeStorage{}, nil)
		defer d.Dispose()

		bad := makeEvent("bad", time.Now().UnixMilli())
		bad.Payload = map[string]any{"bad": make(chan int)}
		d.Enqueue(bad)
		_ = d.Flush()

		if len(http.sentEvents()) != 1 {
			t.Fatalf("expected the event to be sent, got %v", http.sentEvents())
		}
	})

	t.Run("should abort when the network error is a cancelled delay", func(t *testing.T) {
		http := &fakeHTTP{errs: []error{ErrDelayAborted}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) { c.MaxRetries = 3 })
		defer d.Dispose()

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()

		if http.calls() != 1 {
			t.Fatalf("expected no retry, got %d", http.calls())
		}
	})

	t.Run("should stop retrying a network error after dispose", func(t *testing.T) {
		http := &fakeHTTP{errs: []error{errors.New("boom"), errors.New("boom")}}
		d := newTestDispatcher(t, http, &fakeStorage{}, func(c *DispatcherConfig) {
			c.MaxRetries = 5
			c.MinDelay = time.Second
			c.MaxDelay = time.Second
		})

		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		go func() { _ = d.Flush() }()
		waitFor(t, time.Second, func() bool { return http.calls() >= 1 })
		d.Dispose()
		time.Sleep(50 * time.Millisecond)

		if http.calls() != 1 {
			t.Fatalf("expected retries to stop, got %d attempts", http.calls())
		}
	})
}
