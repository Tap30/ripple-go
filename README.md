# Ripple Go SDK

A high-performance, fault-tolerant event tracking SDK for Go services.

Ripple is the Tap30 event tracking system. This module implements the shared
Ripple contract for server-side Go applications: reliable delivery, batching,
retries with exponential backoff, persistence, typed predefined CDP events, and
telemetry hooks.

## Documentation

- [Design and API Contract](https://github.com/Tap30/ripple/blob/main/DESIGN_AND_CONTRACTS.md) -
  The framework-agnostic design principles, architecture, and API contract for
  every Ripple SDK.
- [Event Specs](https://github.com/Tap30/ripple/blob/main/EVENT_SPECS.md) - The
  typed events and shared payload types.
- [Security](https://github.com/Tap30/ripple/blob/main/guides/SECURITY.md),
  [Disaster Recovery](https://github.com/Tap30/ripple/blob/main/guides/DISASTER_RECOVERY.md),
  [Performance Tuning](https://github.com/Tap30/ripple/blob/main/guides/PERFORMANCE_TUNING.md)
- [Agent Guide](AGENTS.md) - Layout, commands, and conventions for working on
  this SDK.

## Installation

```sh
go get github.com/Tap30/ripple-go
```

## Quick Start

```go
package main

import (
	"time"

	ripple "github.com/Tap30/ripple-go"
	"github.com/Tap30/ripple-go/adapters"
)

func main() {
	client, err := ripple.NewClient(ripple.ClientConfig{
		APIKey:         "your-api-key",
		Endpoint:       "https://api.example.com/events",
		StorageAdapter: adapters.NewNoOpStorageAdapter(),
	})
	if err != nil {
		panic(err)
	}
	defer client.Dispose()

	if err := client.Init(); err != nil {
		panic(err)
	}

	client.SetMetadata("app", "checkout")

	_ = client.Identify("user-1", ripple.UserTraits{Email: "user@example.com"})
	_ = client.Clicked(ripple.ClickedPayload{ElementID: "checkout_button"})
	_ = client.Track("checkout_started", map[string]any{"step": 1})

	_ = client.Events().ProductViewed(ripple.ProductViewedPayload{
		Product: ripple.Product{
			ProductID: "sku-1",
			Price:     ripple.Money{Amount: 19.99, Currency: "USD"},
		},
	})

	_ = client.Flush()
	_ = time.Second
}
```

## Configuration

`ClientConfig` fields. Zero values select the default; negative values are
rejected by `NewClient`.

| Field | Default | Description |
| :--- | :--- | :--- |
| `APIKey` | required | API authentication key. |
| `Endpoint` | required | HTTPS endpoint of the Ripple API. |
| `APIKeyHeader` | `"X-API-Key"` | Header used to send the API key. |
| `BatchOptions.Interval` | `10s` | Auto-flush interval. |
| `BatchOptions.Size` | `10` | Events per batch; reaching it triggers a flush. |
| `BatchOptions.MaxPayloadSize` | `65536` | Max serialized bytes per batch. |
| `RetryOptions.MaxAttempts` | `3` (`nil`) | Retry attempts. `ripple.Int(0)` disables retries. |
| `RetryOptions.MinDelay` | `1s` | Delay before the first retry. |
| `RetryOptions.MaxDelay` | `360s` | Backoff cap. |
| `RetryOptions.BackoffFactor` | `2` | Exponential backoff multiplier. |
| `MaxBufferSize` | `50` | Max events held; oldest are evicted (FIFO). Must be `>= BatchOptions.Size`. |
| `EventTTL` | disabled | Drop events older than this at flush time. |
| `HTTPAdapter` | built-in `NetHTTPAdapter` | Transport implementation. |
| `StorageAdapter` | required | Persistence implementation. |
| `LoggerAdapter` | `PrintLoggerAdapter(WARN)` | Internal logging. |
| `EventSampler` | keep all | `func(Event) bool`; return `false` to drop. |
| `Hooks` | none | Telemetry hooks (see below). |
| `TelemetryOptions` | none | Automatic telemetry reporting. |

### MaxBufferSize vs BatchOptions.Size

`MaxBufferSize` must be greater than or equal to `BatchOptions.Size`. Otherwise
the batch size is never reached, events accumulate until evicted, and data is
lost without warning.

## API

### `NewClient(config ClientConfig) (*Client, error)`

Validates configuration and prepares the client. It does not touch storage;
`Init` does.

### `Init() error`

Initializes storage (`StorageAdapter.Init`), restores persisted events, and is
idempotent and safe for concurrent use. `Track` calls it automatically. After
`Dispose`, `Init` starts a fresh lifecycle.

### `Track(name string, payload map[string]any, opts ...TrackOption) error`

Creates and enqueues an event. The payload and metadata are optional. Use
`ripple.WithSchemaVersion("1")` to tag a custom event. An empty name returns an
error; events tracked after `Dispose` are dropped with a warning.

### `Identify(userID string, traits UserTraits) error`

Stores the user ID for all subsequent events and tracks `user_identified` with
the traits.

### `GetAnonymousId() string` / `GetUserId() *string`

Return the anonymous ID (generated when the client is constructed) and the
identified user ID (`nil` when not identified). `Dispose` clears both.

### `SetMetadata(key string, value any)` / `GetMetadata() map[string]any`

Manage metadata attached to every subsequent event. `GetMetadata` returns `nil`
when nothing is set.

### `Clicked`, `Viewed`, `Screen`

Convenience methods for `clicked`, `viewed`, and `screened` events.

### `Events() *EventsNamespace`

Typed methods for every predefined CDP event, for example
`client.Events().OrderCompleted(...)`. Each attaches schema version `"1"`.

### `Flush() error`

Sends all queued events immediately. Flushes are serialized; expired events are
dropped first.

### `Dispose()` / `Close()`

Aborts retries, stops timers, clears the buffer, closes storage, clears metadata
and identity, and releases locks. The client can be initialized again.

## Delivery Behavior

- Events are sent in FIFO order in batches limited by count and payload size.
- `2xx` persists the remaining buffer. `4xx` (including `429`) drops the batch
  without retry. `5xx` and network errors retry with exponential backoff and
  jitter, then re-queue `[...failed, ...buffer]` in order.
- Expired events (`EventTTL`) are dropped at flush time.
- `MaxBufferSize` evicts the oldest events when full.

## Telemetry Hooks

```go
ripple.TelemetryHooks{
	OnFlush:       func(info ripple.FlushInfo) {},
	OnSendSuccess: func(info ripple.SendSuccessInfo) {},
	OnSendFailure: func(info ripple.SendFailureInfo) {},
	OnRetry:       func(info ripple.RetryInfo) {},
	OnDrop:        func(info ripple.DropInfo) {},
	OnEnqueue:     func(info ripple.EnqueueInfo) {},
}
```

Hooks are fire-and-forget; a panicking hook never affects delivery.

`TelemetryOptions{Endpoint: "https://..."}` enables automatic SDK metric
reporting (`sdk_event_*` events) every `FlushInterval` (default `10s`).

## Adapters

```go
type HTTPAdapter interface {
	Send(ctx context.Context, req HTTPAdapterContext) (*HTTPResponse, error)
}

type StorageAdapter interface {
	Init() error
	Save(events []Event) error
	Load() ([]Event, error)
	Clear() error
	Close() error
}
```

Implement these to use a custom transport or storage backend. Return
`*StorageQuotaExceededError` when storage drops events due to quota; the SDK logs
it as a warning.

## Breaking Changes From v1

- `Track` no longer takes per-event metadata; use `SetMetadata`.
- `GetSessionId` was removed; use `GetAnonymousId` and `GetUserId`.
- Flat batching/retry fields moved into `BatchOptions` and `RetryOptions`.
- `HTTPAdapter.Send` now takes a context and `HTTPAdapterContext`.
- `StorageAdapter` requires `Init`.
- `ClientConfig` requires an HTTPS endpoint and a non-zero `MaxBufferSize`
  (defaults to `50`).

## Playground

A two-process demo lives in `playground/`:

```sh
cd playground
make server   # listens on http://localhost:3000/events
make client   # interactive menu in another terminal
```

Use `RIPPLE_PORT` to move the server and `RIPPLE_ENDPOINT` to point the client
at it. The local demo uses plain HTTP; the client adapter rewrites the scheme for
localhost only, because the SDK requires HTTPS endpoints.

## Development

```sh
make test        # unit tests
make check       # format, lint, tests, build, 100% coverage gate
make test-cover  # coverage report
```

Linting uses golangci-lint v2:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
```

## License

MIT. See [LICENSE](LICENSE).
