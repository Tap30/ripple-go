# Ripple Go Adapters

This package contains the adapter interfaces and default implementations for the
Ripple Go SDK.

## Interfaces

### HTTPAdapter

Interface for HTTP communication. Implement this to use custom HTTP clients.

```go
type HTTPAdapter interface {
    Send(ctx context.Context, req HTTPAdapterContext) (*HTTPResponse, error)
}

type HTTPAdapterContext struct {
    Endpoint     string
    Events       []Event
    Headers      map[string]string
    APIKeyHeader string
}
```

**Default implementation:** `NetHTTPAdapter`

- Uses Go's standard `net/http` package
- Sends events as JSON POST requests
- Honors context cancellation and the provided headers

### StorageAdapter

Interface for event persistence. Implement this to use custom storage backends.
All methods must be idempotent.

```go
type StorageAdapter interface {
    Init() error
    Save(events []Event) error
    Load() ([]Event, error)
    Clear() error
    Close() error
}
```

**NoOp implementation:** `NoOpStorageAdapter`

- Performs no storage operations
- Useful when persistence is not required

### LoggerAdapter

Interface for internal SDK logging.

```go
type LoggerAdapter interface {
    Debug(message string, args ...any)
    Info(message string, args ...any)
    Warn(message string, args ...any)
    Error(message string, args ...any)
}
```

**Default implementation:** `PrintLoggerAdapter` (configurable log level)
**NoOp implementation:** `NoOpLoggerAdapter` (silent)

## Types

### StorageQuotaExceededError

Storage adapters should return this error when they cannot save events due to
quota limits. The dispatcher logs it as a warning instead of an error.

```go
type StorageQuotaExceededError struct {
    Message string
    Saved   int
    Dropped int
}
```

When `Message` is empty, `Error()` reports `Storage quota exceeded: dropped N
oldest events, saved M`.

## Custom Implementations

### Example: Custom HTTP Adapter

```go
package main

import (
    "context"

    "github.com/Tap30/ripple-go/adapters"
)

type MyHTTPAdapter struct{}

func (a *MyHTTPAdapter) Send(ctx context.Context, req adapters.HTTPAdapterContext) (*adapters.HTTPResponse, error) {
    // your custom HTTP logic using req.Endpoint, req.Events and req.Headers
    return &adapters.HTTPResponse{Status: 200}, nil
}
```

### Example: File Storage Adapter

```go
package main

import (
    "encoding/json"
    "os"

    "github.com/Tap30/ripple-go/adapters"
)

type FileStorage struct {
    filepath string
}

func (f *FileStorage) Init() error {
    return nil
}

func (f *FileStorage) Save(events []adapters.Event) error {
    data, err := json.Marshal(events)
    if err != nil {
        return err
    }
    return os.WriteFile(f.filepath, data, 0o644)
}

func (f *FileStorage) Load() ([]adapters.Event, error) {
    data, err := os.ReadFile(f.filepath)
    if err != nil {
        if os.IsNotExist(err) {
            return []adapters.Event{}, nil
        }
        return nil, err
    }
    var events []adapters.Event
    if err := json.Unmarshal(data, &events); err != nil {
        return nil, err
    }
    return events, nil
}

func (f *FileStorage) Clear() error {
    err := os.Remove(f.filepath)
    if err != nil && !os.IsNotExist(err) {
        return err
    }
    return nil
}

func (f *FileStorage) Close() error {
    return nil
}
```

### Example: Redis Storage Adapter

```go
package main

import (
    "context"
    "encoding/json"

    "github.com/Tap30/ripple-go/adapters"
    "github.com/redis/go-redis/v9"
)

type RedisStorage struct {
    client *redis.Client
    key    string
}

func (r *RedisStorage) Init() error {
    return r.client.Ping(context.Background()).Err()
}

func (r *RedisStorage) Save(events []adapters.Event) error {
    data, err := json.Marshal(events)
    if err != nil {
        return err
    }
    return r.client.Set(context.Background(), r.key, data, 0).Err()
}

func (r *RedisStorage) Load() ([]adapters.Event, error) {
    data, err := r.client.Get(context.Background(), r.key).Result()
    if err == redis.Nil {
        return []adapters.Event{}, nil
    }
    if err != nil {
        return nil, err
    }
    var events []adapters.Event
    if err := json.Unmarshal([]byte(data), &events); err != nil {
        return nil, err
    }
    return events, nil
}

func (r *RedisStorage) Clear() error {
    return r.client.Del(context.Background(), r.key).Err()
}

func (r *RedisStorage) Close() error {
    return r.client.Close()
}
```

## Usage with Client

Adapters are configured via `ClientConfig` in `NewClient()`:

```go
package main

import (
    ripple "github.com/Tap30/ripple-go"
    "github.com/Tap30/ripple-go/adapters"
)

func main() {
    client, err := ripple.NewClient(ripple.ClientConfig{
        APIKey:         "your-api-key",
        Endpoint:       "https://api.example.com/events",
        HTTPAdapter:    adapters.NewNetHTTPAdapter(),
        StorageAdapter: adapters.NewNoOpStorageAdapter(),
        LoggerAdapter:  adapters.NewPrintLoggerAdapter(adapters.LogLevelDebug),
    })
    if err != nil {
        panic(err)
    }
    defer client.Dispose()

    if err := client.Init(); err != nil {
        panic(err)
    }

    _ = client.Track("event", nil)
}
```
