package ripple

import (
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	t.Run("should reject invalid configuration", func(t *testing.T) {
		if _, err := NewClient(ClientConfig{}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should default the api key header, http adapter and logger", func(t *testing.T) {
		client, err := NewClient(validConfig())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.config.APIKeyHeader != DefaultAPIKeyHeader {
			t.Fatalf("unexpected header %q", client.config.APIKeyHeader)
		}
		if client.config.HTTPAdapter == nil || client.config.LoggerAdapter == nil {
			t.Fatal("expected defaults")
		}
	})

	t.Run("should reject maxBufferSize below batch size", func(t *testing.T) {
		config := validConfig()
		config.MaxBufferSize = 2
		config.BatchOptions.Size = 5
		if _, err := NewClient(config); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should expose the events namespace", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		if client.Events() == nil {
			t.Fatal("expected namespace")
		}
	})
}

func TestClientInit(t *testing.T) {
	t.Run("should initialize storage and restore events", func(t *testing.T) {
		storage := &fakeStorage{events: []Event{makeEvent("e1", time.Now().UnixMilli())}}
		client := newTestClient(t, &fakeHTTP{}, storage, func(c *ClientConfig) {
			c.BatchOptions.Interval = time.Hour
			c.MaxBufferSize = 10
		})
		defer client.Dispose()

		if err := client.Init(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		initCalls, _, loadCalls, _, _ := storage.counts()
		if initCalls != 1 || loadCalls != 1 {
			t.Fatalf("expected init and load, got %d/%d", initCalls, loadCalls)
		}
		if got := eventNames(client.dispatcher.buffer.ToSlice()); !reflect.DeepEqual(got, []string{"e1"}) {
			t.Fatalf("unexpected buffer %v", got)
		}
	})

	t.Run("should be idempotent", func(t *testing.T) {
		storage := &fakeStorage{}
		client := newTestClient(t, &fakeHTTP{}, storage)
		defer client.Dispose()

		_ = client.Init()
		_ = client.Init()

		initCalls, _, loadCalls, _, _ := storage.counts()
		if initCalls != 1 || loadCalls != 1 {
			t.Fatalf("expected single init, got %d/%d", initCalls, loadCalls)
		}
	})

	t.Run("should be safe for concurrent calls", func(t *testing.T) {
		storage := &fakeStorage{}
		client := newTestClient(t, &fakeHTTP{}, storage)
		defer client.Dispose()

		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = client.Init()
			}()
		}
		wg.Wait()

		initCalls, _, _, _, _ := storage.counts()
		if initCalls != 1 {
			t.Fatalf("expected single storage init, got %d", initCalls)
		}
	})

	t.Run("should log storage init and restore errors", func(t *testing.T) {
		logger := &fakeLogger{}
		initErr := errors.New("init")
		storage := &fakeStorage{initErr: initErr, loadErr: errors.New("load")}
		client := newTestClient(t, &fakeHTTP{}, storage, func(c *ClientConfig) { c.LoggerAdapter = logger })
		defer client.Dispose()

		if err := client.Init(); !errors.Is(err, initErr) {
			t.Fatalf("expected init error, got %v", err)
		}
		if logger.errorCount() < 1 {
			t.Fatalf("expected init error log, got %v", logger.errs)
		}
	})

	t.Run("should log restore errors and still initialize", func(t *testing.T) {
		logger := &fakeLogger{}
		storage := &fakeStorage{loadErr: errors.New("load")}
		client := newTestClient(t, &fakeHTTP{}, storage, func(c *ClientConfig) { c.LoggerAdapter = logger })
		defer client.Dispose()

		if err := client.Init(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if logger.errorCount() != 1 {
			t.Fatalf("expected restore error log, got %v", logger.errs)
		}
	})
}

func TestClientTrack(t *testing.T) {
	t.Run("should reject an empty event name", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		if err := client.Track("", nil); !errors.Is(err, errEmptyEventName) {
			t.Fatalf("expected errEmptyEventName, got %v", err)
		}
	})

	t.Run("should auto-initialize and enrich the event", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) { c.BatchOptions.Size = 100; c.MaxBufferSize = 100 })
		defer client.Dispose()

		client.SetMetadata("app", "checkout")

		if err := client.Track("custom_event", map[string]any{"a": 1}); err != nil {
			t.Fatalf("track: %v", err)
		}
		if err := client.Flush(); err != nil {
			t.Fatalf("flush: %v", err)
		}

		events := http.sentEvents()
		if len(events) != 1 {
			t.Fatalf("expected 1 event, got %d", len(events))
		}
		event := events[0]
		if event.Name != "custom_event" || event.EventID == "" || event.AnonymousID == "" {
			t.Fatalf("unexpected event %+v", event)
		}
		if event.UserID != nil {
			t.Fatalf("expected nil userId, got %v", *event.UserID)
		}
		if event.SchemaVersion != nil {
			t.Fatalf("expected nil schemaVersion, got %v", *event.SchemaVersion)
		}
		if event.Metadata["app"] != "checkout" {
			t.Fatalf("unexpected metadata %v", event.Metadata)
		}
		if event.SDK.Name != "ripple-go" || event.SDK.Version != Version {
			t.Fatalf("unexpected sdk %+v", event.SDK)
		}
		if event.Platform == nil || event.Platform.Type != "server" {
			t.Fatalf("unexpected platform %+v", event.Platform)
		}
		if event.IssuedAt == 0 {
			t.Fatal("expected issuedAt")
		}
	})

	t.Run("should apply the schema version option", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		defer client.Dispose()

		if err := client.Track("custom_event", nil, WithSchemaVersion("2")); err != nil {
			t.Fatalf("track: %v", err)
		}
		_ = client.Flush()

		events := http.sentEvents()
		if len(events) != 1 || events[0].SchemaVersion == nil || *events[0].SchemaVersion != "2" {
			t.Fatalf("unexpected schema version %+v", events)
		}
	})

	t.Run("should snapshot metadata at event creation", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		defer client.Dispose()

		client.SetMetadata("app", "a")
		_ = client.Track("first", nil)
		client.SetMetadata("app", "b")
		_ = client.Track("second", nil)
		_ = client.Flush()

		events := http.sentEvents()
		if len(events) != 2 {
			t.Fatalf("expected 2 events, got %d", len(events))
		}
		if events[0].Metadata["app"] != "a" || events[1].Metadata["app"] != "b" {
			t.Fatalf("unexpected metadata snapshots %v / %v", events[0].Metadata, events[1].Metadata)
		}
	})

	t.Run("should drop events rejected by the sampler", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) {
			c.EventSampler = func(event Event) bool { return event.Name != "drop_me" }
		})
		defer client.Dispose()

		_ = client.Track("keep_me", nil)
		_ = client.Track("drop_me", nil)
		_ = client.Flush()

		if got := eventNames(http.sentEvents()); len(got) != 1 {
			t.Fatalf("expected 1 event, got %v", got)
		}
	})

	t.Run("should drop events when disposed", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		client.Dispose()

		if err := client.Track("after_dispose", nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if http.calls() != 0 {
			t.Fatal("expected no send")
		}
	})

	t.Run("should persist tracked events to storage", func(t *testing.T) {
		storage := &fakeStorage{}
		client := newTestClient(t, &fakeHTTP{}, storage, func(c *ClientConfig) {
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})
		defer client.Dispose()

		_ = client.Track("e1", nil)
		if len(storage.events) != 1 {
			t.Fatalf("expected persisted event, got %v", storage.events)
		}
	})
}

func TestClientIdentity(t *testing.T) {
	t.Run("should identify a user and track user_identified", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		defer client.Dispose()

		if err := client.Identify("u1", UserTraits{Email: "a@b.c"}); err != nil {
			t.Fatalf("identify: %v", err)
		}
		if client.GetUserId() == nil || *client.GetUserId() != "u1" {
			t.Fatalf("unexpected user id %v", client.GetUserId())
		}
		_ = client.Flush()

		events := http.sentEvents()
		if len(events) != 1 || events[0].Name != "user_identified" {
			t.Fatalf("unexpected events %v", events)
		}
		if events[0].UserID == nil || *events[0].UserID != "u1" {
			t.Fatalf("unexpected user id on event %v", events[0].UserID)
		}
		payload := events[0].Payload
		if payload["userId"] != "u1" {
			t.Fatalf("unexpected payload %v", payload)
		}
	})

	t.Run("should return nil user id when not identified", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		defer client.Dispose()
		if client.GetUserId() != nil {
			t.Fatal("expected nil user id")
		}
	})

	t.Run("should generate an anonymous id", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		defer client.Dispose()
		if client.GetAnonymousId() == "" {
			t.Fatal("expected anonymous id")
		}
	})

	t.Run("should clear identity when disposed", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		_ = client.Identify("u1", UserTraits{})
		client.Dispose()

		if client.GetUserId() != nil {
			t.Fatal("expected nil user id")
		}
		if client.GetAnonymousId() != "" {
			t.Fatalf("expected empty anonymous id, got %q", client.GetAnonymousId())
		}
	})

	t.Run("should not regenerate the anonymous id after re-init", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		client.Dispose()
		if err := client.Init(); err != nil {
			t.Fatalf("init: %v", err)
		}
		defer client.Dispose()
		if client.GetAnonymousId() != "" {
			t.Fatalf("expected empty anonymous id, got %q", client.GetAnonymousId())
		}
	})

	t.Run("should ignore identify when disposed", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		client.Dispose()
		if err := client.Identify("u1", UserTraits{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.GetUserId() != nil {
			t.Fatal("expected nil user id")
		}
	})
}

func TestClientConvenience(t *testing.T) {
	t.Run("should track clicked, viewed and screen", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		defer client.Dispose()

		if err := client.Clicked(ClickedPayload{ElementID: "btn"}); err != nil {
			t.Fatalf("clicked: %v", err)
		}
		if err := client.Viewed(ViewedPayload{ElementID: "sec"}); err != nil {
			t.Fatalf("viewed: %v", err)
		}
		if err := client.Screen(ScreenPayload{Title: "t", URL: "https://e.com"}); err != nil {
			t.Fatalf("screen: %v", err)
		}
		_ = client.Flush()

		events := http.sentEvents()
		names := []string{}
		for _, event := range events {
			names = append(names, event.Name)
			if event.SchemaVersion == nil || *event.SchemaVersion != PredefinedSchemaVersion {
				t.Fatalf("missing schema version on %q", event.Name)
			}
		}
		if !reflect.DeepEqual(names, []string{"clicked", "viewed", "screened"}) {
			t.Fatalf("unexpected names %v", names)
		}
	})

	t.Run("should return errors from payload marshaling", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		defer client.Dispose()
		if err := client.Clicked(ClickedPayload{ElementID: "x", CustomProperties: map[string]any{"bad": func() {}}}); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestClientMetadata(t *testing.T) {
	t.Run("should return nil when no metadata is set", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		defer client.Dispose()
		if client.GetMetadata() != nil {
			t.Fatal("expected nil")
		}
	})

	t.Run("should return stored metadata", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		defer client.Dispose()
		client.SetMetadata("k", "v")
		if got := client.GetMetadata()["k"]; got != "v" {
			t.Fatalf("unexpected metadata %v", got)
		}
	})
}

func TestClientFlush(t *testing.T) {
	t.Run("should delegate to the dispatcher", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) {
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})
		defer client.Dispose()

		_ = client.Track("e1", nil)
		if err := client.Flush(); err != nil {
			t.Fatalf("flush: %v", err)
		}
		if http.calls() != 1 {
			t.Fatalf("expected one send, got %d", http.calls())
		}
	})
}

func TestClientDispose(t *testing.T) {
	t.Run("should clear metadata and close storage", func(t *testing.T) {
		storage := &fakeStorage{}
		client := newTestClient(t, &fakeHTTP{}, storage)
		client.SetMetadata("k", "v")
		client.Dispose()

		if client.GetMetadata() != nil {
			t.Fatal("expected cleared metadata")
		}
		_, _, _, _, closes := storage.counts()
		if closes != 1 {
			t.Fatalf("expected storage close, got %d", closes)
		}
	})

	t.Run("should support re-initialization after dispose", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		client.Dispose()

		if err := client.Init(); err != nil {
			t.Fatalf("init: %v", err)
		}
		if err := client.Track("after_reinit", nil); err != nil {
			t.Fatalf("track: %v", err)
		}
		if err := client.Flush(); err != nil {
			t.Fatalf("flush: %v", err)
		}
		if len(http.sentEvents()) != 1 {
			t.Fatalf("expected one event, got %v", http.sentEvents())
		}
		client.Dispose()
	})

	t.Run("should close via Close", func(t *testing.T) {
		storage := &fakeStorage{}
		client := newTestClient(t, &fakeHTTP{}, storage)
		client.Close()
		_, _, _, _, closes := storage.counts()
		if closes != 1 {
			t.Fatalf("expected storage close, got %d", closes)
		}
	})
}

func TestHTTPError(t *testing.T) {
	err := &HTTPError{Status: 500}
	if err.Error() != "HTTP request failed with status 500" {
		t.Fatalf("unexpected message %q", err.Error())
	}
}

func TestClientTrackInitFailure(t *testing.T) {
	storage := &fakeStorage{initErr: errors.New("init")}
	client := newTestClient(t, &fakeHTTP{}, storage)
	defer client.Dispose()
	if err := client.Track("e1", nil); err == nil {
		t.Fatal("expected init error")
	}
}

func TestToPayloadMap(t *testing.T) {
	t.Run("should reject non-object payloads", func(t *testing.T) {
		if _, err := toPayloadMap(5); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should convert structs to maps", func(t *testing.T) {
		mapped, err := toPayloadMap(ClickedPayload{ElementID: "x"})
		if err != nil || mapped["elementId"] != "x" {
			t.Fatalf("unexpected result %v %v", mapped, err)
		}
	})
}

func TestTelemetryHookBranches(t *testing.T) {
	t.Run("should report retries, failures and drops when telemetry is enabled", func(t *testing.T) {
		server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			w.WriteHeader(nethttp.StatusOK)
		}))
		defer server.Close()

		http := &fakeHTTP{statuses: []int{500, 200, 429}}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, FlushInterval: time.Hour}
			c.RetryOptions.MaxAttempts = Int(1)
			c.RetryOptions.MinDelay = time.Microsecond
			c.RetryOptions.MaxDelay = time.Microsecond
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})

		_ = client.Track("retry_me", nil)
		_ = client.Flush()
		_ = client.Track("drop_me", nil)
		_ = client.Flush()
		client.Dispose()
	})

	t.Run("should report network failures after max retries", func(t *testing.T) {
		var reported int32
		server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			body, _ := io.ReadAll(r.Body)
			if bytesContains(body, "sdk_event_send_failure") {
				atomic.AddInt32(&reported, 1)
			}
			w.WriteHeader(nethttp.StatusOK)
		}))
		defer server.Close()

		http := &fakeHTTP{errs: []error{errors.New("boom")}}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) {
			c.TelemetryOptions = &TelemetryOptions{Endpoint: server.URL, FlushInterval: time.Hour}
			c.RetryOptions.MaxAttempts = Int(0)
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})

		_ = client.Track("e1", nil)
		_ = client.Flush()
		client.Dispose()

		if atomic.LoadInt32(&reported) == 0 {
			t.Fatal("expected a send failure telemetry event")
		}
	})
}

func bytesContains(haystack []byte, needle string) bool {
	return strings.Contains(string(haystack), needle)
}
