package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// HTTPClient is the built-in HTTP adapter using net/http.
type HTTPClient struct {
	client *http.Client
}

var _ HTTPAdapter = (*HTTPClient)(nil)

// NewHTTPClient creates the built-in HTTP adapter.
func NewHTTPClient() *HTTPClient {
	return &HTTPClient{client: &http.Client{}}
}

// NewHTTPClientWithClient creates an HTTP adapter using a custom http.Client.
func NewHTTPClientWithClient(client *http.Client) *HTTPClient {
	if client == nil {
		client = &http.Client{}
	}
	return &HTTPClient{client: client}
}

// Send posts the events to the request endpoint.
func (h *HTTPClient) Send(ctx context.Context, req HTTPAdapterContext) (*HTTPResponse, error) {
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
