package ripple

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"
)

func TestCalculateBackoff(t *testing.T) {
	t.Run("should follow minDelay*backoffFactor^attempt capped at maxDelay", func(t *testing.T) {
		minDelay := time.Second
		maxDelay := time.Minute
		backoff := CalculateBackoff(2, minDelay, maxDelay, 2)
		if backoff < 4*time.Second || backoff > 5*time.Second {
			t.Fatalf("expected ~4s+jitter, got %s", backoff)
		}
	})

	t.Run("should cap the exponential part at maxDelay", func(t *testing.T) {
		backoff := CalculateBackoff(10, time.Second, 2*time.Second, 2)
		if backoff < 2*time.Second || backoff > 3*time.Second {
			t.Fatalf("expected ~2s+jitter, got %s", backoff)
		}
	})

	t.Run("should use minDelay for attempt zero", func(t *testing.T) {
		backoff := CalculateBackoff(0, 500*time.Millisecond, time.Minute, 2)
		if backoff < 500*time.Millisecond || backoff > 1500*time.Millisecond {
			t.Fatalf("expected ~500ms+jitter, got %s", backoff)
		}
	})

	t.Run("should return a value within Math range for factor 0", func(t *testing.T) {
		backoff := CalculateBackoff(3, time.Second, time.Minute, 0)
		if backoff < 0 || backoff > MaxJitter {
			t.Fatalf("expected jitter only, got %s", backoff)
		}
	})

	t.Run("should add jitter below MaxJitter", func(t *testing.T) {
		for i := 0; i < 20; i++ {
			jitter := RandomJitter()
			if jitter < 0 || jitter >= MaxJitter {
				t.Fatalf("jitter out of range: %s", jitter)
			}
		}
	})
}

func TestDelay(t *testing.T) {
	t.Run("should return nil after the duration", func(t *testing.T) {
		if err := Delay(context.Background(), time.Millisecond); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("should return ErrDelayAborted when the context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := Delay(ctx, time.Second); err != ErrDelayAborted {
			t.Fatalf("expected ErrDelayAborted, got %v", err)
		}
	})

	t.Run("should use Background when the context is nil", func(t *testing.T) {
		if err := Delay(nil, time.Millisecond); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})
}

func TestGenerateID(t *testing.T) {
	t.Run("should return a UUID v4", func(t *testing.T) {
		uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
		id := GenerateID()
		if !uuid.MatchString(id) {
			t.Fatalf("not a UUID v4: %q", id)
		}
	})

	t.Run("should generate unique IDs", func(t *testing.T) {
		seen := map[string]bool{}
		for i := 0; i < 100; i++ {
			id := GenerateID()
			if seen[id] {
				t.Fatalf("duplicate id %q", id)
			}
			seen[id] = true
		}
	})
}

func TestGenerateIDFailure(t *testing.T) {
	t.Run("should return an empty string when the random source fails", func(t *testing.T) {
		original := randomRead
		randomRead = func([]byte) (int, error) { return 0, errors.New("no entropy") }
		t.Cleanup(func() { randomRead = original })

		if id := GenerateID(); id != "" {
			t.Fatalf("expected empty id, got %q", id)
		}
	})
}
