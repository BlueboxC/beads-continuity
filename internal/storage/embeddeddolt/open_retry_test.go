package embeddeddolt

import (
	"context"
	"testing"
	"time"
)

func TestActivityOpenBackoffUsesShortRetryWindows(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	activityCtx := WithActivityOpenRetry(ctx)
	deadline, _ := ctx.Deadline()
	if got, ok := activityCtx.Deadline(); !ok || got != deadline {
		t.Fatal("activity open changed the caller deadline")
	}
	activity := openRetryBackoff(activityCtx)
	for range 32 {
		if got := activity.NextBackOff(); got <= 0 || got > 250*time.Millisecond {
			t.Fatalf("activity open retry interval = %v", got)
		}
	}
	ordinary := openRetryBackoff(ctx)
	if ordinary.MaxInterval != 5*time.Second || ordinary.InitialInterval != 500*time.Millisecond {
		t.Fatalf("ordinary open retry intervals = %v, %v", ordinary.InitialInterval, ordinary.MaxInterval)
	}
}
