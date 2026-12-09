package ripple

import (
	"fmt"
	"time"

	"github.com/Tap30/ripple-go/adapters"
)

// Re-export adapter types for convenience.
type (
	// Event represents a trackable analytics event.
	Event = adapters.Event
	// SdkInfo contains information about the tracking SDK.
	SdkInfo = adapters.SdkInfo
	// Platform describes the runtime environment.
	Platform = adapters.Platform
	// PlatformInfo describes a platform component.
	PlatformInfo = adapters.PlatformInfo
	// EventMetadata contains optional metadata associated with an event.
	EventMetadata = adapters.EventMetadata
	// HTTPAdapter defines the interface used to perform HTTP requests.
	HTTPAdapter = adapters.HTTPAdapter
	// HTTPAdapterContext carries request data for an HTTPAdapter.
	HTTPAdapterContext = adapters.HTTPAdapterContext
	// HTTPResponse represents a response returned by an HTTPAdapter.
	HTTPResponse = adapters.HTTPResponse
	// StorageAdapter defines the interface used for event persistence.
	StorageAdapter = adapters.StorageAdapter
	// LoggerAdapter defines the interface used for internal SDK logging.
	LoggerAdapter = adapters.LoggerAdapter
	// LogLevel represents the severity level for logging.
	LogLevel = adapters.LogLevel
	// StorageQuotaExceededError indicates the storage quota has been exceeded.
	StorageQuotaExceededError = adapters.StorageQuotaExceededError
)

// ServerPlatform returns the server platform descriptor.
func ServerPlatform() *Platform {
	return adapters.ServerPlatform()
}

// Log levels re-exported for convenience.
const (
	LogLevelDebug = adapters.LogLevelDebug
	LogLevelInfo  = adapters.LogLevelInfo
	LogLevelWarn  = adapters.LogLevelWarn
	LogLevelError = adapters.LogLevelError
	LogLevelNone  = adapters.LogLevelNone
)

// HTTPError represents an HTTP error response.
// Can be used by custom HTTPAdapter implementations to wrap HTTP errors.
type HTTPError struct {
	Status int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP request failed with status %d", e.Status)
}

// Int returns a pointer to n. It is a convenience helper for
// RetryOptions.MaxAttempts.
func Int(n int) *int { return &n }

// BatchOptions controls batching. Zero values mean "use the default".
type BatchOptions struct {
	// Interval is the auto-flush interval. Default: 10s.
	Interval time.Duration
	// Size is the max events per batch and triggers auto-flush. Default: 10.
	Size int
	// MaxPayloadSize is the max serialized payload size in bytes per batch.
	// Default: 65536.
	MaxPayloadSize int
}

// RetryOptions controls retries. Zero values mean "use the default".
type RetryOptions struct {
	// MaxAttempts is the max retry attempts. nil means default 3; a pointer to
	// 0 disables retries.
	MaxAttempts *int
	// MinDelay is the delay before the first retry. Default: 1s.
	MinDelay time.Duration
	// MaxDelay caps the backoff delay. Default: 360s.
	MaxDelay time.Duration
	// BackoffFactor multiplies the delay on each retry. Default: 2.
	BackoffFactor float64
}

// TelemetryOptions configures automatic SDK telemetry reporting.
type TelemetryOptions struct {
	// Disabled disables automatic telemetry reporting.
	Disabled bool
	// Endpoint receives the telemetry events.
	Endpoint string
	// FlushInterval is the interval between telemetry flushes. Default: 10s.
	FlushInterval time.Duration
}

// ClientConfig configures a Client.
type ClientConfig struct {
	// APIKey authorizes requests. Required.
	APIKey string
	// Endpoint is the base HTTPS URL of the Ripple API. Required.
	Endpoint string
	// APIKeyHeader is the HTTP header name used to send the API key.
	// Default: "X-API-Key".
	APIKeyHeader string
	// BatchOptions controls batching.
	BatchOptions BatchOptions
	// RetryOptions controls retries.
	RetryOptions RetryOptions
	// MaxBufferSize is the max events held in memory and storage. Default: 50.
	// Oldest events are evicted (FIFO) when exceeded.
	MaxBufferSize int
	// EventTTL drops events older than this at flush time. Zero disables it.
	EventTTL time.Duration
	// HTTPAdapter performs HTTP requests. Default: built-in NetHTTPAdapter.
	HTTPAdapter HTTPAdapter
	// StorageAdapter persists events. Required.
	StorageAdapter StorageAdapter
	// LoggerAdapter performs internal logging. Default: PrintLoggerAdapter(WARN).
	LoggerAdapter LoggerAdapter
	// EventSampler decides whether an event is enqueued. nil keeps all events.
	EventSampler func(Event) bool
	// Hooks observe SDK lifecycle events.
	Hooks TelemetryHooks
	// TelemetryOptions enables automatic telemetry reporting.
	TelemetryOptions *TelemetryOptions
}

// DispatcherConfig is the resolved dispatcher configuration.
type DispatcherConfig struct {
	APIKey         string
	APIKeyHeader   string
	Endpoint       string
	FlushInterval  time.Duration
	MaxBatchSize   int
	MaxPayloadSize int
	MaxRetries     int
	MinDelay       time.Duration
	MaxDelay       time.Duration
	BackoffFactor  float64
	MaxBufferSize  int
	EventTTL       time.Duration
	Logger         LoggerAdapter
	Hooks          TelemetryHooks
}

// Default configuration values.
const (
	DefaultFlushInterval     = 10 * time.Second
	DefaultBatchSize         = 10
	DefaultMaxPayloadSize    = 65536
	DefaultMaxAttempts       = 3
	DefaultMinDelay          = time.Second
	DefaultMaxDelay          = 360 * time.Second
	DefaultBackoffFactor     = 2.0
	DefaultMaxBufferSize     = 50
	DefaultAPIKeyHeader      = "X-API-Key"
	DefaultTelemetryInterval = 10 * time.Second
)
