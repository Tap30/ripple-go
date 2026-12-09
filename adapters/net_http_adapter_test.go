package adapters

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNetHTTPAdapter(t *testing.T) {
	t.Run("should post events with headers and decode the status", func(t *testing.T) {
		var body []byte
		var headers http.Header
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ = io.ReadAll(r.Body)
			headers = r.Header.Clone()
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer server.Close()

		client := NewNetHTTPAdapter()
		response, err := client.Send(context.Background(), HTTPAdapterContext{
			Endpoint:     server.URL,
			Events:       []Event{{Name: "e1"}},
			Headers:      map[string]string{"X-API-Key": "secret"},
			APIKeyHeader: "X-API-Key",
		})
		if err != nil {
			t.Fatalf("send: %v", err)
		}
		if response.Status != http.StatusAccepted {
			t.Fatalf("unexpected status %d", response.Status)
		}
		if headers.Get("X-API-Key") != "secret" || headers.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected headers %v", headers)
		}

		var payload struct {
			Events []Event `json:"events"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(payload.Events) != 1 || payload.Events[0].Name != "e1" {
			t.Fatalf("unexpected payload %s", body)
		}
	})

	t.Run("should use a custom http client", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := NewNetHTTPAdapterWithClient(server.Client())
		if _, err := client.Send(context.Background(), HTTPAdapterContext{Endpoint: server.URL}); err != nil {
			t.Fatalf("send: %v", err)
		}
	})

	t.Run("should fall back to a default client when nil is given", func(t *testing.T) {
		client := NewNetHTTPAdapterWithClient(nil)
		if client.client == nil {
			t.Fatal("expected default client")
		}
	})

	t.Run("should return an error on invalid requests", func(t *testing.T) {
		client := NewNetHTTPAdapter()
		if _, err := client.Send(context.Background(), HTTPAdapterContext{Endpoint: "http://[::1"}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should return an error when the request fails", func(t *testing.T) {
		client := NewNetHTTPAdapter()
		if _, err := client.Send(context.Background(), HTTPAdapterContext{Endpoint: "https://127.0.0.1:1"}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("should return an error when marshaling fails", func(t *testing.T) {
		client := NewNetHTTPAdapter()
		if _, err := client.Send(context.Background(), HTTPAdapterContext{
			Endpoint: "https://example.com",
			Events:   []Event{{Payload: map[string]any{"bad": make(chan int)}}},
		}); err == nil {
			t.Fatal("expected error")
		}
	})
}
