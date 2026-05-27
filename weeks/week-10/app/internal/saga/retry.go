package saga

import (
	"context"
	"time"
)

func RetryForever(ctx context.Context, delay time.Duration, fn func(context.Context) error) error {
	for {
		if err := fn(ctx); err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
