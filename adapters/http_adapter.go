package adapters

import "context"

// HTTPResponse represents the response from an HTTP request.
type HTTPResponse struct {
	Status int
	Data   any
}

// HTTPAdapterContext carries everything an adapter needs to perform a request.
type HTTPAdapterContext struct {
	// Endpoint is the API endpoint URL.
	Endpoint string
	// Events are the events to send.
	Events []Event
	// Headers are the HTTP headers to include, including the API key.
	Headers map[string]string
	// APIKeyHeader is the header name used for the API key.
	APIKeyHeader string
}

// HTTPAdapter is an interface for HTTP communication.
// Implement this interface to use custom HTTP clients.
type HTTPAdapter interface {
	// Send sends events to the configured endpoint.
	//
	// The context controls cancellation (e.g. on dispose).
	Send(ctx context.Context, req HTTPAdapterContext) (*HTTPResponse, error)
}
