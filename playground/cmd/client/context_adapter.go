package main

import (
	"context"
	"strings"
	"time"

	"github.com/Tap30/ripple-go/adapters"
)

// ContextAwareHTTPAdapter wraps the standard adapter with a configurable timeout.
type ContextAwareHTTPAdapter struct {
	adapter *adapters.NetHTTPAdapter
	timeout time.Duration
}

// NewContextAwareHTTPAdapter creates an adapter with the given per-request timeout.
func NewContextAwareHTTPAdapter(timeout time.Duration) *ContextAwareHTTPAdapter {
	return &ContextAwareHTTPAdapter{
		adapter: adapters.NewNetHTTPAdapter(),
		timeout: timeout,
	}
}

// Send adds a timeout to the context and delegates to the built-in client.
func (c *ContextAwareHTTPAdapter) Send(ctx context.Context, req adapters.HTTPAdapterContext) (*adapters.HTTPResponse, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	// The demo server is plain HTTP locally; the SDK requires an HTTPS
	// endpoint, so rewrite the scheme for localhost only.
	req.Endpoint = localizeEndpoint(req.Endpoint)
	return c.adapter.Send(ctx, req)
}

func localizeEndpoint(endpoint string) string {
	if strings.HasPrefix(endpoint, "https://localhost") {
		return strings.Replace(endpoint, "https://localhost", "http://127.0.0.1", 1)
	}
	if strings.HasPrefix(endpoint, "https://127.0.0.1") {
		return strings.Replace(endpoint, "https://", "http://", 1)
	}
	return endpoint
}

// SetTimeout updates the per-request timeout.
func (c *ContextAwareHTTPAdapter) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}
