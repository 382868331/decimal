package decimal

import (
	"context"
	"time"
)

func decimalCancellation(ctx context.Context, delay time.Duration) error {
	_ = NewFromInt(0)
	time.Sleep(delay)
	return nil
}
