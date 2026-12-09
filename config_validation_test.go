package ripple

import (
	"strings"
	"testing"
)

func validConfig() ClientConfig {
	return ClientConfig{
		APIKey:         "key",
		Endpoint:       "https://api.example.com/events",
		StorageAdapter: &fakeStorage{},
	}
}

func TestValidateConfig(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ClientConfig)
		want   string
	}{
		{"missing apiKey", func(c *ClientConfig) { c.APIKey = "" }, "`apiKey` must be provided"},
		{"missing endpoint", func(c *ClientConfig) { c.Endpoint = "" }, "`endpoint` must be provided"},
		{"non-https endpoint", func(c *ClientConfig) { c.Endpoint = "http://api.example.com" }, "valid HTTPS URL"},
		{"invalid endpoint", func(c *ClientConfig) { c.Endpoint = "::bad::" }, "valid HTTPS URL"},
		{"missing storageAdapter", func(c *ClientConfig) { c.StorageAdapter = nil }, "`storageAdapter` must be provided"},
		{"negative interval", func(c *ClientConfig) { c.BatchOptions.Interval = -1 }, "`batchOptions.interval`"},
		{"negative size", func(c *ClientConfig) { c.BatchOptions.Size = -1 }, "`batchOptions.size`"},
		{"negative maxPayloadSize", func(c *ClientConfig) { c.BatchOptions.MaxPayloadSize = -1 }, "`batchOptions.maxPayloadSize`"},
		{"negative maxAttempts", func(c *ClientConfig) { c.RetryOptions.MaxAttempts = Int(-1) }, "`retryOptions.maxAttempts`"},
		{"negative minDelay", func(c *ClientConfig) { c.RetryOptions.MinDelay = -1 }, "`retryOptions.minDelay`"},
		{"negative maxDelay", func(c *ClientConfig) { c.RetryOptions.MaxDelay = -1 }, "`retryOptions.maxDelay`"},
		{"negative backoffFactor", func(c *ClientConfig) { c.RetryOptions.BackoffFactor = -1 }, "`retryOptions.backoffFactor`"},
		{"negative maxBufferSize", func(c *ClientConfig) { c.MaxBufferSize = -1 }, "`maxBufferSize`"},
		{"negative eventTtl", func(c *ClientConfig) { c.EventTTL = -1 }, "`eventTtl`"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := validConfig()
			tc.mutate(&config)
			err := validateConfig(config)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %q", tc.want, err.Error())
			}
		})
	}

	t.Run("should accept zero values as defaults", func(t *testing.T) {
		if err := validateConfig(validConfig()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("should accept a zero retry pointer", func(t *testing.T) {
		config := validConfig()
		config.RetryOptions.MaxAttempts = Int(0)
		if err := validateConfig(config); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestResolveDispatcherConfig(t *testing.T) {
	t.Run("should apply defaults", func(t *testing.T) {
		config := resolveDispatcherConfig(validConfig(), &fakeLogger{}, TelemetryHooks{})
		if config.FlushInterval != DefaultFlushInterval ||
			config.MaxBatchSize != DefaultBatchSize ||
			config.MaxPayloadSize != DefaultMaxPayloadSize ||
			config.MaxRetries != DefaultMaxAttempts ||
			config.MinDelay != DefaultMinDelay ||
			config.MaxDelay != DefaultMaxDelay ||
			config.BackoffFactor != DefaultBackoffFactor ||
			config.MaxBufferSize != DefaultMaxBufferSize {
			t.Fatalf("defaults not applied: %+v", config)
		}
	})

	t.Run("should honor explicit values", func(t *testing.T) {
		config := validConfig()
		config.BatchOptions.Interval = 2
		config.BatchOptions.Size = 4
		config.BatchOptions.MaxPayloadSize = 10
		config.RetryOptions.MaxAttempts = Int(0)
		config.RetryOptions.MinDelay = 3
		config.RetryOptions.MaxDelay = 5
		config.RetryOptions.BackoffFactor = 7
		config.MaxBufferSize = 9
		resolved := resolveDispatcherConfig(config, &fakeLogger{}, TelemetryHooks{})
		if resolved.FlushInterval != 2 || resolved.MaxBatchSize != 4 || resolved.MaxPayloadSize != 10 ||
			resolved.MaxRetries != 0 || resolved.MinDelay != 3 || resolved.MaxDelay != 5 ||
			resolved.BackoffFactor != 7 || resolved.MaxBufferSize != 9 {
			t.Fatalf("explicit values not honored: %+v", resolved)
		}
	})

}
