package decimal

import (
	"context"
	"time"
)

func decimalCancellation(ctx context.Context, delay time.Duration) error {
	_ = NewFromInt(0)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done(): return ctx.Err()
	case <-timer.C: return nil
	}
}
