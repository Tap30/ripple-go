package ripple

import (
	"context"
	"crypto/rand"
	"errors"
	mrand "math/rand/v2"
	"time"
)

// MaxJitter is the upper bound (exclusive) of the random jitter added to backoff.
const MaxJitter = 1000 * time.Millisecond

// ErrDelayAborted is returned when a delay is cancelled through its context.
var ErrDelayAborted = errors.New("delay aborted")

// CalculateBackoff returns the exponential backoff delay with jitter.
//
// Formula: min(minDelay * backoffFactor^attempt, maxDelay) + random(0..1000ms)
func CalculateBackoff(attempt int, minDelay, maxDelay time.Duration, backoffFactor float64) time.Duration {
	delay := float64(minDelay)
	if attempt > 0 {
		delay = float64(minDelay) * pow(backoffFactor, attempt)
	}
	if delay > float64(maxDelay) {
		delay = float64(maxDelay)
	}
	return time.Duration(delay) + RandomJitter()
}

func pow(base float64, exp int) float64 {
	result := 1.0
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

// RandomJitter returns a random duration in [0, MaxJitter).
func RandomJitter() time.Duration {
	return time.Duration(mrand.Int64N(int64(MaxJitter)))
}

// Delay waits for the given duration or until the context is cancelled.
// It returns ErrDelayAborted when cancelled.
func Delay(ctx context.Context, d time.Duration) error {
	if ctx == nil {
		ctx = context.Background()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ErrDelayAborted
	case <-timer.C:
		return nil
	}
}

// randomRead is a seam for deterministic failure tests.
var randomRead = rand.Read

// GenerateID returns a random UUID v4 string.
func GenerateID() string {
	b := make([]byte, 16)
	if _, err := randomRead(b); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	const hex = "0123456789abcdef"
	out := make([]byte, 36)
	pos := 0
	for i, v := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out[pos] = '-'
			pos++
		}
		out[pos] = hex[v>>4]
		out[pos+1] = hex[v&0x0f]
		pos += 2
	}
	return string(out)
}
