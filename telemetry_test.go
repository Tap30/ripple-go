package ripple

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestTelemetryHooks(t *testing.T) {
	t.Run("should fire hooks and keep delivery working when a hook panics", func(t *testing.T) {
		var enqueued, flushed, succeeded int32
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.Hooks = TelemetryHooks{
				OnEnqueue: func(EnqueueInfo) { panic("enqueue") },
				OnFlush: func(FlushInfo) {
					atomic.AddInt32(&flushed, 1)
					panic("flush")
				},
				OnSendSuccess: func(SendSuccessInfo) { atomic.AddInt32(&succeeded, 1) },
				OnDrop:        func(DropInfo) { panic("drop") },
			}
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})
		defer client.Dispose()

		_ = client.Track("e1", nil)
		_ = client.Flush()

		if atomic.LoadInt32(&flushed) != 1 || atomic.LoadInt32(&succeeded) != 1 {
			t.Fatalf("expected hooks to fire, got flush=%d success=%d", flushed, succeeded)
		}
		_ = enqueued
	})

	t.Run("should ignore unset hooks", func(t *testing.T) {
		d := newTestDispatcher(t, &fakeHTTP{}, &fakeStorage{}, func(c *DispatcherConfig) { c.Hooks = TelemetryHooks{} })
		defer d.Dispose()
		d.Enqueue(makeEvent("e1", time.Now().UnixMilli()))
		_ = d.Flush()
	})
}

func TestTelemetryPayloadWireFormat(t *testing.T) {
	received := make(chan []map[string]any, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read telemetry request: %v", err)
			return
		}
		var payload struct {
			Events []map[string]any `json:"events"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("unmarshal telemetry request: %v", err)
			return
		}
		received <- payload.Events
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	retryInfo := make(chan RetryInfo, 1)
	client := newTestClient(t, &fakeHTTP{statuses: []int{http.StatusServiceUnavailable, http.StatusOK}}, &fakeStorage{}, func(c *ClientConfig) {
		c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, FlushInterval: time.Hour}
		c.RetryOptions.MinDelay = 10 * time.Millisecond
		c.RetryOptions.MaxDelay = 10 * time.Millisecond
		c.BatchOptions.Size = 100
		c.MaxBufferSize = 100
		c.Hooks.OnRetry = func(info RetryInfo) { retryInfo <- info }
	})

	_ = client.Track("e1", nil)
	if err := client.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}

	var retry RetryInfo
	select {
	case retry = <-retryInfo:
	case <-time.After(2 * time.Second):
		t.Fatal("expected retry hook")
	}
	client.Dispose()

	var events []map[string]any
	select {
	case events = <-received:
	case <-time.After(2 * time.Second):
		t.Fatal("expected telemetry request")
	}
	if len(events) != 3 {
		t.Fatalf("expected flush, retry, and success telemetry events, got %d", len(events))
	}

	for _, event := range events {
		payload, ok := event["payload"].(map[string]any)
		if !ok {
			t.Fatalf("telemetry event has no payload map: %v", event)
		}
		switch event["name"] {
		case "sdk_event_flush":
			if payload["eventCount"] != float64(1) || payload["batchCount"] != float64(1) {
				t.Fatalf("unexpected flush payload: %v", payload)
			}
			if _, ok := payload["EventCount"]; ok {
				t.Fatal("flush payload must not contain PascalCase keys")
			}
		case "sdk_event_retry":
			if payload["attempt"] != float64(retry.Attempt) {
				t.Fatalf("unexpected retry attempt: %v", payload)
			}
			if payload["delay"] != float64(retry.Delay.Milliseconds()) {
				t.Fatalf("retry delay must be milliseconds: payload=%v hook=%s", payload, retry.Delay)
			}
		case "sdk_event_send_success":
			if payload["batchSize"] != float64(1) || payload["status"] != float64(http.StatusOK) {
				t.Fatalf("unexpected success payload: %v", payload)
			}
		default:
			t.Fatalf("unexpected telemetry event: %v", event)
		}
	}
}

func TestAutomaticTelemetry(t *testing.T) {
	t.Run("should post telemetry events to the configured endpoint", func(t *testing.T) {
		received := make(chan []map[string]any, 4)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-API-Key") != "key" {
				t.Errorf("missing api key header: %v", r.Header)
			}
			body, _ := io.ReadAll(r.Body)
			var payload struct {
				Events []map[string]any `json:"events"`
			}
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Errorf("unmarshal: %v", err)
			}
			received <- payload.Events
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, FlushInterval: 10 * time.Millisecond}
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})

		_ = client.Track("e1", nil)
		_ = client.Flush()

		select {
		case events := <-received:
			if len(events) == 0 {
				t.Fatal("expected telemetry events")
			}
			if events[0]["name"] == "" {
				t.Fatalf("unexpected telemetry event %v", events[0])
			}
		case <-time.After(2 * time.Second):
			t.Fatal("telemetry was not posted")
		}
		client.Dispose()
	})

	t.Run("should flush pending telemetry on dispose", func(t *testing.T) {
		received := make(chan struct{}, 4)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			received <- struct{}{}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, FlushInterval: time.Hour}
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})

		_ = client.Track("e1", nil)
		_ = client.Flush()
		client.Dispose()

		select {
		case <-received:
		case <-time.After(2 * time.Second):
			t.Fatal("telemetry was not flushed on dispose")
		}
	})

	t.Run("should not report when disabled", func(t *testing.T) {
		var calls int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, Disabled: true, FlushInterval: 10 * time.Millisecond}
		})
		defer client.Dispose()

		_ = client.Track("e1", nil)
		_ = client.Flush()
		time.Sleep(50 * time.Millisecond)

		if atomic.LoadInt32(&calls) != 0 {
			t.Fatal("expected no telemetry posts")
		}
		if client.telemetry != nil {
			t.Fatal("expected no reporter")
		}
	})

	t.Run("should not create a reporter without an endpoint", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{}
		})
		defer client.Dispose()
		if client.telemetry != nil {
			t.Fatal("expected no reporter")
		}
	})
}

func TestTelemetryReporterBranches(t *testing.T) {
	t.Run("should ignore an invalid endpoint", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "http://[::1", FlushInterval: time.Hour}, telemetryContext{
			GetMetadata:  func() map[string]any { return nil },
			GetSDK:       func() SdkInfo { return SdkInfo{} },
			GetAnonymous: func() string { return "" },
		})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", telemetryFlushPayload{})
		reporter.flush()
	})

	t.Run("should ignore posts that fail", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		endpoint := server.URL
		server.Close()

		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: endpoint, FlushInterval: time.Hour}, telemetryContext{
			GetMetadata:  func() map[string]any { return nil },
			GetSDK:       func() SdkInfo { return SdkInfo{} },
			GetAnonymous: func() string { return "" },
		})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", telemetryFlushPayload{})
		reporter.flush()
	})

	t.Run("should skip unmarshalable telemetry payloads", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "https://example.com", FlushInterval: time.Hour}, telemetryContext{
			GetMetadata:  func() map[string]any { return nil },
			GetSDK:       func() SdkInfo { return SdkInfo{} },
			GetAnonymous: func() string { return "" },
		})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", make(chan int))
		if reporter.buffer.Size() != 0 {
			t.Fatal("expected nothing buffered")
		}
	})

	t.Run("should do nothing when flushing an empty buffer", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "https://example.com", FlushInterval: time.Hour}, telemetryContext{
			GetMetadata:  func() map[string]any { return nil },
			GetSDK:       func() SdkInfo { return SdkInfo{} },
			GetAnonymous: func() string { return "" },
		})
		defer reporter.dispose()
		reporter.flush()
	})
}

func TestTelemetryReporterDefaultsAndErrors(t *testing.T) {
	t.Run("should default the interval and tolerate a nil context", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "https://example.com"}, telemetryContext{})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", telemetryFlushPayload{EventCount: 1})
		if reporter.buffer.Size() != 1 {
			t.Fatalf("expected one buffered event, got %d", reporter.buffer.Size())
		}
		reporter.flush()
	})

	t.Run("should skip disabled reporters", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Disabled: true, Endpoint: "https://example.com", FlushInterval: time.Hour}, telemetryContext{})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", telemetryFlushPayload{})
		if reporter.buffer.Size() != 0 {
			t.Fatal("expected nothing buffered")
		}
	})

	t.Run("should skip payloads that cannot become an object", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "https://example.com", FlushInterval: time.Hour}, telemetryContext{})
		defer reporter.dispose()

		reporter.report("sdk_event_flush", 5)
		if reporter.buffer.Size() != 0 {
			t.Fatal("expected nothing buffered")
		}
	})

	t.Run("should ignore events that cannot be marshaled when flushing", func(t *testing.T) {
		reporter := newTelemetryReporter(TelemetryOptions{Endpoint: "https://example.com", FlushInterval: time.Hour}, telemetryContext{})
		defer reporter.dispose()

		reporter.buffer.Enqueue(Event{Name: "bad", Payload: map[string]any{"bad": make(chan int)}})
		reporter.flush()
	})
}
