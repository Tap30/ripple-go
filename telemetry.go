package ripple

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// FlushInfo is provided to OnFlush.
type FlushInfo struct {
	EventCount int
	BatchCount int
}

// SendSuccessInfo is provided to OnSendSuccess.
type SendSuccessInfo struct {
	BatchSize int
	Status    int
}

// SendFailureInfo is provided to OnSendFailure.
type SendFailureInfo struct {
	BatchSize int
	Error     string
	Attempt   int
}

// RetryInfo is provided to OnRetry.
type RetryInfo struct {
	Attempt int
	Delay   time.Duration
}

// DropReason describes why events were dropped.
type DropReason string

// Drop reasons.
const (
	DropReasonExpired     DropReason = "expired"
	DropReasonSampled     DropReason = "sampled"
	DropReasonClientError DropReason = "client_error"
)

// DropInfo is provided to OnDrop.
type DropInfo struct {
	EventCount int
	Reason     DropReason
}

type telemetryFlushPayload struct {
	EventCount int `json:"eventCount"`
	BatchCount int `json:"batchCount"`
}

type telemetrySendSuccessPayload struct {
	BatchSize int `json:"batchSize"`
	Status    int `json:"status"`
}

type telemetrySendFailurePayload struct {
	BatchSize int    `json:"batchSize"`
	Error     string `json:"error"`
	Attempt   int    `json:"attempt"`
}

type telemetryRetryPayload struct {
	Attempt int   `json:"attempt"`
	DelayMs int64 `json:"delay"`
}

type telemetryDropPayload struct {
	EventCount int        `json:"eventCount"`
	Reason     DropReason `json:"reason"`
}

func telemetryFlushPayloadFrom(info FlushInfo) telemetryFlushPayload {
	payload := telemetryFlushPayload{}
	payload.EventCount = info.EventCount
	payload.BatchCount = info.BatchCount
	return payload
}

func telemetrySendSuccessPayloadFrom(info SendSuccessInfo) telemetrySendSuccessPayload {
	payload := telemetrySendSuccessPayload{}
	payload.BatchSize = info.BatchSize
	payload.Status = info.Status
	return payload
}

func telemetrySendFailurePayloadFrom(info SendFailureInfo) telemetrySendFailurePayload {
	payload := telemetrySendFailurePayload{}
	payload.BatchSize = info.BatchSize
	payload.Error = info.Error
	payload.Attempt = info.Attempt
	return payload
}

func telemetryRetryPayloadFrom(info RetryInfo) telemetryRetryPayload {
	payload := telemetryRetryPayload{}
	payload.Attempt = info.Attempt
	payload.DelayMs = info.Delay.Milliseconds()
	return payload
}

func telemetryDropPayloadFrom(info DropInfo) telemetryDropPayload {
	payload := telemetryDropPayload{}
	payload.EventCount = info.EventCount
	payload.Reason = info.Reason
	return payload
}

// EnqueueInfo is provided to OnEnqueue.
type EnqueueInfo struct {
	BufferSize int
}

// TelemetryHooks observes SDK lifecycle events. All hooks are optional.
type TelemetryHooks struct {
	OnFlush       func(FlushInfo)
	OnSendSuccess func(SendSuccessInfo)
	OnSendFailure func(SendFailureInfo)
	OnRetry       func(RetryInfo)
	OnDrop        func(DropInfo)
	OnEnqueue     func(EnqueueInfo)
}

// safeHooks returns hooks that recover panics so a failing hook never affects
// delivery.
func safeHooks(hooks TelemetryHooks) TelemetryHooks {
	return TelemetryHooks{
		OnFlush: func(info FlushInfo) {
			guard(func() { hooks.OnFlush(info) }, hooks.OnFlush != nil)
		},
		OnSendSuccess: func(info SendSuccessInfo) {
			guard(func() { hooks.OnSendSuccess(info) }, hooks.OnSendSuccess != nil)
		},
		OnSendFailure: func(info SendFailureInfo) {
			guard(func() { hooks.OnSendFailure(info) }, hooks.OnSendFailure != nil)
		},
		OnRetry: func(info RetryInfo) {
			guard(func() { hooks.OnRetry(info) }, hooks.OnRetry != nil)
		},
		OnDrop: func(info DropInfo) {
			guard(func() { hooks.OnDrop(info) }, hooks.OnDrop != nil)
		},
		OnEnqueue: func(info EnqueueInfo) {
			guard(func() { hooks.OnEnqueue(info) }, hooks.OnEnqueue != nil)
		},
	}
}

func guard(fn func(), set bool) {
	if !set {
		return
	}
	defer func() {
		_ = recover()
	}()
	fn()
}

// telemetryContext supplies fields for automatic telemetry events.
type telemetryContext struct {
	APIKey       string
	APIKeyHeader string
	GetUserID    func() *string
	GetMetadata  func() map[string]any
	GetPlatform  func() *Platform
	GetSDK       func() SdkInfo
	GetAnonymous func() string
	HTTPClient   *http.Client
}

const telemetryBufferCapacity = 50

type telemetryReporter struct {
	options TelemetryOptions
	ctx     telemetryContext
	buffer  *Buffer[Event]
	stop    chan struct{}
	done    chan struct{}
	once    sync.Once
}

func newTelemetryReporter(options TelemetryOptions, ctx telemetryContext) *telemetryReporter {
	interval := options.FlushInterval
	if interval <= 0 {
		interval = DefaultTelemetryInterval
	}
	buf, _ := NewBuffer[Event](telemetryBufferCapacity)
	reporter := &telemetryReporter{
		options: TelemetryOptions{
			Disabled:      options.Disabled,
			Endpoint:      options.Endpoint,
			FlushInterval: interval,
		},
		ctx:    ctx,
		buffer: buf,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	go reporter.loop(interval)
	return reporter
}

func (r *telemetryReporter) loop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer close(r.done)
	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
			r.flush()
		}
	}
}

func (r *telemetryReporter) report(name string, payload any) {
	if r.options.Disabled {
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	payloadMap := map[string]any{}
	if err := json.Unmarshal(raw, &payloadMap); err != nil {
		return
	}
	event := Event{
		Name:        name,
		Payload:     payloadMap,
		Platform:    callGetPlatform(r.ctx.GetPlatform),
		SDK:         callGetSDK(r.ctx.GetSDK),
		IssuedAt:    time.Now().UnixMilli(),
		AnonymousID: callGetString(r.ctx.GetAnonymous),
		EventID:     GenerateID(),
		Metadata:    callGetMetadata(r.ctx.GetMetadata),
		UserID:      callGetUserID(r.ctx.GetUserID),
	}
	schema := PredefinedSchemaVersion
	event.SchemaVersion = &schema
	r.buffer.Enqueue(event)
}

func callGetPlatform(fn func() *Platform) *Platform {
	if fn == nil {
		return nil
	}
	return fn()
}

func callGetSDK(fn func() SdkInfo) SdkInfo {
	if fn == nil {
		return SdkInfo{Name: "ripple-go", Version: Version}
	}
	return fn()
}

func callGetString(fn func() string) string {
	if fn == nil {
		return ""
	}
	return fn()
}

func callGetMetadata(fn func() map[string]any) map[string]any {
	if fn == nil {
		return nil
	}
	return fn()
}

func callGetUserID(fn func() *string) *string {
	if fn == nil {
		return nil
	}
	return fn()
}

func (r *telemetryReporter) flush() {
	events := r.buffer.ToSlice()
	if len(events) == 0 {
		return
	}
	r.buffer.Clear()

	body, err := json.Marshal(map[string]any{"events": events})
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, r.options.Endpoint, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if r.options.Endpoint != "" {
		req.Header.Set(r.ctx.APIKeyHeader, r.ctx.APIKey)
	}

	client := r.ctx.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

func (r *telemetryReporter) dispose() {
	r.once.Do(func() {
		close(r.stop)
		<-r.done
		r.flush()
	})
}
