package ripple

import (
	"errors"
	"net/url"
	"strings"
)

// validateConfig validates a ClientConfig. Zero values are treated as defaults,
// so only negatives and missing required values are rejected.
func validateConfig(config ClientConfig) error {
	if config.APIKey == "" {
		return errors.New("`apiKey` must be provided in `config`.")
	}
	if config.Endpoint == "" {
		return errors.New("`endpoint` must be provided in `config`.")
	}
	if !isHTTPSURL(config.Endpoint) {
		return errors.New("`endpoint` must be a valid HTTPS URL.")
	}
	if config.StorageAdapter == nil {
		return errors.New("`storageAdapter` must be provided in `config`.")
	}
	if config.BatchOptions.Interval < 0 {
		return errors.New("`batchOptions.interval` must be a positive number.")
	}
	if config.BatchOptions.Size < 0 {
		return errors.New("`batchOptions.size` must be a positive number.")
	}
	if config.BatchOptions.MaxPayloadSize < 0 {
		return errors.New("`batchOptions.maxPayloadSize` must be a positive number.")
	}
	if config.RetryOptions.MaxAttempts != nil && *config.RetryOptions.MaxAttempts < 0 {
		return errors.New("`retryOptions.maxAttempts` must be a non-negative number.")
	}
	if config.RetryOptions.MinDelay < 0 {
		return errors.New("`retryOptions.minDelay` must be a positive number.")
	}
	if config.RetryOptions.MaxDelay < 0 {
		return errors.New("`retryOptions.maxDelay` must be a positive number.")
	}
	if config.RetryOptions.BackoffFactor < 0 {
		return errors.New("`retryOptions.backoffFactor` must be a positive number.")
	}
	if config.MaxBufferSize < 0 {
		return errors.New("`maxBufferSize` must be a positive number.")
	}
	if config.EventTTL < 0 {
		return errors.New("`eventTtl` must be a non-negative number.")
	}
	return nil
}

func isHTTPSURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") && parsed.Host != ""
}

// resolveDispatcherConfig applies defaults and returns the effective config.
func resolveDispatcherConfig(config ClientConfig, logger LoggerAdapter, hooks TelemetryHooks) DispatcherConfig {
	if config.MaxBufferSize == 0 {
		config.MaxBufferSize = DefaultMaxBufferSize
	}
	if config.BatchOptions.Interval == 0 {
		config.BatchOptions.Interval = DefaultFlushInterval
	}
	if config.BatchOptions.Size == 0 {
		config.BatchOptions.Size = DefaultBatchSize
	}
	if config.BatchOptions.MaxPayloadSize == 0 {
		config.BatchOptions.MaxPayloadSize = DefaultMaxPayloadSize
	}
	if config.RetryOptions.MinDelay == 0 {
		config.RetryOptions.MinDelay = DefaultMinDelay
	}
	if config.RetryOptions.MaxDelay == 0 {
		config.RetryOptions.MaxDelay = DefaultMaxDelay
	}
	if config.RetryOptions.BackoffFactor == 0 {
		config.RetryOptions.BackoffFactor = DefaultBackoffFactor
	}

	maxAttempts := DefaultMaxAttempts
	if config.RetryOptions.MaxAttempts != nil {
		maxAttempts = *config.RetryOptions.MaxAttempts
	}

	return DispatcherConfig{
		APIKey:         config.APIKey,
		APIKeyHeader:   config.APIKeyHeader,
		Endpoint:       config.Endpoint,
		FlushInterval:  config.BatchOptions.Interval,
		MaxBatchSize:   config.BatchOptions.Size,
		MaxPayloadSize: config.BatchOptions.MaxPayloadSize,
		MaxRetries:     maxAttempts,
		MinDelay:       config.RetryOptions.MinDelay,
		MaxDelay:       config.RetryOptions.MaxDelay,
		BackoffFactor:  config.RetryOptions.BackoffFactor,
		MaxBufferSize:  config.MaxBufferSize,
		EventTTL:       config.EventTTL,
		Logger:         logger,
		Hooks:          hooks,
	}
}
