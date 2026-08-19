package proctor

import (
	"context"
	"errors"
)

func (m *Monitor) deliverWithRetry(ctx context.Context, candidate string) error {
	var last error
	for attempt := 0; attempt <= m.retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = m.transport.Deliver(ctx, candidate)
		if last == nil {
			return nil
		}
		if errors.Is(last, context.Canceled) || errors.Is(last, context.DeadlineExceeded) {
			return last
		}
	}
	return last
}
