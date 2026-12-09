# Ripple Go SDK - Agent Guide

Guidance for working on `ripple-go`. Read the root `AGENTS.md` and the
[Design and API Contract](../ripple/DESIGN_AND_CONTRACTS.md) first.

## Layout

Single Go package at the repository root (`package ripple`) plus the `adapters`
subpackage.

| File | Responsibility |
| :--- | :--- |
| `ripple_client.go` | Client facade: config validation, init/dispose lifecycle, track, identity, convenience events, telemetry wiring. |
| `types.go` | Public config types (`ClientConfig`, `BatchOptions`, `RetryOptions`, `TelemetryOptions`), errors, adapter re-exports, defaults. |
| `config_validation.go` | `validateConfig` and `resolveDispatcherConfig` (defaults, `maxBufferSize >= batch size`). |
| `dispatcher.go` | Buffer, batching, flush, TTL, retry/backoff, storage persistence. |
| `buffer.go` | Fixed-capacity FIFO ring buffer. |
| `mutex.go` | Disposable mutex with `Release`/`Reset`. |
| `utils.go` | `CalculateBackoff`, `Delay`, `ErrDelayAborted`, `GenerateID`. |
| `metadata_manager.go` | Global metadata store (`GetAll` returns `nil` when empty). |
| `telemetry.go` | Hook types, panic-safe hooks, automatic telemetry reporter. |
| `event_specs_*.go` | Predefined event payloads and shared types. |
| `events_namespace.go` | Typed methods for predefined events. |
| `version.go` | SDK version reported in events. |
| `adapters/` | `HTTPAdapter`, `StorageAdapter`, `LoggerAdapter`, built-ins. |

Tests mirror the TypeScript reference files (`ripple-ts/internals/core/*.test.ts`)
one-to-one. The mapping lives in
`../specs/001-sync-go-sdk/test-map.md`.

## Commands

```sh
make test        # go test ./...
make test-cover  # coverage percentage
make check       # fmt-check, lint (go vet + golangci-lint), tests, build, 100% coverage gate
make fmt         # gofmt -s -w .
make lint        # go vet + golangci-lint
```

Linting requires golangci-lint v2
(`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2`).

`make check` must pass before finishing any change. Coverage must stay at 100%;
any exclusion needs an inline justification.

## Conventions

- Standard library only in the core. HTTPS endpoints only. No hardcoded secrets.
- Zero config values mean "use the default"; negatives are invalid.
  `RetryOptions.MaxAttempts` is `*int` so `ripple.Int(0)` can disable retries.
- Preserve the shared contract: field names (JSON tags) match
  `ripple/EVENT_SPECS.md` exactly.
- Public API is thread-safe; guard shared state with `stateMu`, `Buffer`,
  `Mutex`, or `sync` primitives.
- Behavior changes must update `ripple/` and be ported to every SDK. Reference
  SDKs are ported from, not edited, unless a discrepancy is approved.
- Commits follow semantic-release conventions; breaking changes need a
  `BREAKING CHANGE:` footer.

## Documentation

- [Design and API Contract](https://github.com/Tap30/ripple/blob/main/DESIGN_AND_CONTRACTS.md)
- [Event Specs](https://github.com/Tap30/ripple/blob/main/EVENT_SPECS.md)
- [Security](https://github.com/Tap30/ripple/blob/main/guides/SECURITY.md)
- [Disaster Recovery](https://github.com/Tap30/ripple/blob/main/guides/DISASTER_RECOVERY.md)
- [Performance Tuning](https://github.com/Tap30/ripple/blob/main/guides/PERFORMANCE_TUNING.md)

## Known Divergence

Kotlin keeps the anonymous ID across `dispose()`; the spec and Go clear it. This
is recorded in `../specs/001-sync-go-sdk/gap-list.md` (D3).
