package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// NetHTTPAdapter is the built-in HTTP adapter using net/http.
type NetHTTPAdapter struct {
	client *http.Client
}

var _ HTTPAdapter = (*NetHTTPAdapter)(nil)

// NewNetHTTPAdapter creates the built-in HTTP adapter.
func NewNetHTTPAdapter() *NetHTTPAdapter {
	return &NetHTTPAdapter{client: &http.Client{}}
}

// NewNetHTTPAdapterWithClient creates an HTTP adapter using a custom http.Client.
func NewNetHTTPAdapterWithClient(client *http.Client) *NetHTTPAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &NetHTTPAdapter{client: client}
}

// Send posts the events to the request endpoint.
func (h *NetHTTPAdapter) Send(ctx context.Context, req HTTPAdapterContext) (*HTTPResponse, error) {
	body, err := json.Marshal(map[string]any{"events": req.Events})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal events: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, req.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}
	if httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	resp, err := h.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, _ := io.ReadAll(resp.Body)

	return &HTTPResponse{Status: resp.StatusCode, Data: data}, nil
}
