package ripple

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// TrackOption customizes Track.
type TrackOption func(*trackOptions)

type trackOptions struct {
	schemaVersion *string
}

// WithSchemaVersion sets the schema version of a tracked event.
func WithSchemaVersion(version string) TrackOption {
	return func(options *trackOptions) {
		options.schemaVersion = &version
	}
}

// Client is the public Ripple client facade.
type Client struct {
	config      ClientConfig
	dispatcher  *Dispatcher
	metadata    *MetadataManager
	logger      LoggerAdapter
	telemetry   *telemetryReporter
	initOnce    *sync.Once
	stateMu     sync.RWMutex
	initialized bool
	disposed    bool
	anonymousID string
	userID      *string
	events      *EventsNamespace
	platform    *Platform
	sdkInfo     SdkInfo
}

var errEmptyEventName = errors.New("event name cannot be empty")

// NewClient creates a new Ripple client.
func NewClient(config ClientConfig) (*Client, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	if config.APIKeyHeader == "" {
		config.APIKeyHeader = DefaultAPIKeyHeader
	}
	if config.HTTPAdapter == nil {
		config.HTTPAdapter = NewDefaultHTTPAdapter()
	}
	if config.LoggerAdapter == nil {
		config.LoggerAdapter = NewDefaultLogger()
	}

	client := &Client{
		config:      config,
		metadata:    NewMetadataManager(),
		logger:      config.LoggerAdapter,
		initOnce:    &sync.Once{},
		anonymousID: GenerateID(),
		platform:    ServerPlatform(),
		sdkInfo:     SdkInfo{Name: "ripple-go", Version: Version},
	}
	client.events = &EventsNamespace{client: client, logger: client.logger}

	hooks := safeHooks(config.Hooks)
	if config.TelemetryOptions != nil && !config.TelemetryOptions.Disabled && config.TelemetryOptions.Endpoint != "" {
		client.telemetry = newTelemetryReporter(*config.TelemetryOptions, telemetryContext{
			APIKey:       config.APIKey,
			APIKeyHeader: config.APIKeyHeader,
			GetUserID:    client.GetUserId,
			GetMetadata:  client.GetMetadata,
			GetPlatform:  client.getPlatform,
			GetSDK:       client.getSdkInfo,
			GetAnonymous: client.GetAnonymousId,
		})
		hooks = withTelemetry(hooks, client.telemetry)
	}

	dispatcherConfig := resolveDispatcherConfig(config, client.logger, hooks)

	dispatcher, err := NewDispatcher(dispatcherConfig, config.HTTPAdapter, config.StorageAdapter)
	if err != nil {
		return nil, err
	}
	client.dispatcher = dispatcher

	return client, nil
}

// Init initializes the client and restores persisted events. It is idempotent
// and safe for concurrent use.
func (c *Client) Init() error {
	c.stateMu.Lock()
	if c.initialized {
		c.stateMu.Unlock()
		return nil
	}
	once := c.initOnce
	c.stateMu.Unlock()

	var err error
	once.Do(func() {
		err = c.initialize()
	})
	return err
}

func (c *Client) initialize() error {
	if err := c.config.StorageAdapter.Init(); err != nil {
		c.logger.Error("Failed to initialize storage adapter")
		return err
	}
	// Restore logs its own failures and never prevents initialization.
	_ = c.dispatcher.Restore()

	c.stateMu.Lock()
	c.initialized = true
	c.disposed = false
	c.stateMu.Unlock()
	return nil
}

// Track records an event.
//
// An empty name returns an error. Events tracked after Dispose are dropped.
// Track auto-initializes the client when needed.
func (c *Client) Track(name string, payload map[string]any, opts ...TrackOption) error {
	if name == "" {
		return errEmptyEventName
	}

	if c.isDisposed() {
		c.logger.Warn("Cannot track event: Client has been disposed")
		return nil
	}

	if err := c.Init(); err != nil {
		return err
	}

	options := trackOptions{}
	for _, opt := range opts {
		opt(&options)
	}

	event := c.buildEvent(name, payload, options.schemaVersion)

	if c.config.EventSampler != nil && !c.config.EventSampler(event) {
		return nil
	}

	c.dispatcher.Enqueue(event)
	return nil
}

func (c *Client) buildEvent(name string, payload map[string]any, schemaVersion *string) Event {
	return Event{
		Name:          name,
		Payload:       payload,
		Metadata:      c.metadata.GetAll(),
		Platform:      c.platform,
		SDK:           c.sdkInfo,
		IssuedAt:      time.Now().UnixMilli(),
		AnonymousID:   c.GetAnonymousId(),
		EventID:       GenerateID(),
		SchemaVersion: schemaVersion,
		UserID:        c.GetUserId(),
	}
}

// SetMetadata sets a metadata value attached to all subsequent events.
func (c *Client) SetMetadata(key string, value any) {
	c.metadata.Set(key, value)
}

// GetMetadata returns all metadata, or nil when none is set.
func (c *Client) GetMetadata() map[string]any {
	return c.metadata.GetAll()
}

// GetAnonymousId returns the anonymous ID.
func (c *Client) GetAnonymousId() string {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.anonymousID
}

// GetUserId returns the current user ID, or nil when not identified.
func (c *Client) GetUserId() *string {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.userID
}

// Identify associates a user ID and tracks a user_identified event.
func (c *Client) Identify(userID string, traits UserTraits) error {
	if c.isDisposed() {
		c.logger.Warn("Cannot track event: Client has been disposed")
		return nil
	}

	c.stateMu.Lock()
	c.userID = &userID
	c.stateMu.Unlock()

	return c.trackPredefined("user_identified", UserIdentifiedPayload{UserID: userID, Traits: traits})
}

// Clicked tracks a click event.
func (c *Client) Clicked(payload ClickedPayload) error {
	return c.trackPredefined("clicked", payload)
}

// Viewed tracks a view event.
func (c *Client) Viewed(payload ViewedPayload) error {
	return c.trackPredefined("viewed", payload)
}

// Screen tracks a screen view event.
func (c *Client) Screen(payload ScreenPayload) error {
	return c.trackPredefined("screened", payload)
}

func (c *Client) trackPredefined(name string, payload any) error {
	mapped, err := toPayloadMap(payload)
	if err != nil {
		c.logger.Error("Failed to marshal event payload")
		return err
	}
	return c.Track(name, mapped, WithSchemaVersion(PredefinedSchemaVersion))
}

func toPayloadMap(payload any) (map[string]any, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Flush immediately sends all queued events.
func (c *Client) Flush() error {
	return c.dispatcher.Flush()
}

// Dispose releases resources and resets the client. Init may be called again
// afterwards. The anonymous ID is cleared and not regenerated.
func (c *Client) Dispose() {
	if c.telemetry != nil {
		c.telemetry.dispose()
	}
	c.dispatcher.Dispose()
	c.metadata.Clear()

	c.stateMu.Lock()
	c.userID = nil
	c.disposed = true
	c.anonymousID = ""
	c.initialized = false
	c.initOnce = &sync.Once{}
	c.stateMu.Unlock()
}

// Close is an alias for Dispose for idiomatic Go cleanup.
func (c *Client) Close() {
	c.Dispose()
}

// Events returns the typed namespace for predefined CDP events.
func (c *Client) Events() *EventsNamespace {
	return c.events
}

func (c *Client) isDisposed() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.disposed
}

func (c *Client) getPlatform() *Platform {
	return c.platform
}

func (c *Client) getSdkInfo() SdkInfo {
	return c.sdkInfo
}

func withTelemetry(hooks TelemetryHooks, reporter *telemetryReporter) TelemetryHooks {
	return TelemetryHooks{
		OnFlush: func(info FlushInfo) {
			reporter.report("sdk_event_flush", telemetryFlushPayloadFrom(info))
			hooks.OnFlush(info)
		},
		OnSendSuccess: func(info SendSuccessInfo) {
			reporter.report("sdk_event_send_success", telemetrySendSuccessPayloadFrom(info))
			hooks.OnSendSuccess(info)
		},
		OnSendFailure: func(info SendFailureInfo) {
			reporter.report("sdk_event_send_failure", telemetrySendFailurePayloadFrom(info))
			hooks.OnSendFailure(info)
		},
		OnRetry: func(info RetryInfo) {
			reporter.report("sdk_event_retry", telemetryRetryPayloadFrom(info))
			hooks.OnRetry(info)
		},
		OnDrop: func(info DropInfo) {
			reporter.report("sdk_event_drop", telemetryDropPayloadFrom(info))
			hooks.OnDrop(info)
		},
		OnEnqueue: func(info EnqueueInfo) {
			hooks.OnEnqueue(info)
		},
	}
}
