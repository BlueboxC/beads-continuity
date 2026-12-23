package embeddeddolt

import (
	"context"
	"time"

	"github.com/cenkalti/backoff/v4"
)

type activityOpenRetryKey struct{}

// WithActivityOpenRetry keeps the existing opener responsive under short-lived
// contention. The driver's error classification and caller deadline still
// govern every attempt. No operation is retried after acquiring the engine.
func WithActivityOpenRetry(ctx context.Context) context.Context {
	return context.WithValue(ctx, activityOpenRetryKey{}, true)
}

func openRetryBackoff(ctx context.Context) *backoff.ExponentialBackOff {
	if ctx.Value(activityOpenRetryKey{}) == true {
		return backoff.NewExponentialBackOff(
			backoff.WithInitialInterval(40*time.Millisecond),
			backoff.WithMaxInterval(200*time.Millisecond),
			backoff.WithRandomizationFactor(0.25),
			backoff.WithMaxElapsedTime(0),
		)
	}
	return backoff.NewExponentialBackOff(
		backoff.WithMaxInterval(5*time.Second),
		backoff.WithMaxElapsedTime(0),
	)
}
