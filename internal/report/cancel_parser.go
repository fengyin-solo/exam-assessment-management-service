package report

import "context"

type CancelParser struct{}

func (CancelParser) Snapshot(ctx context.Context, v []string) []string {
	select {
	case <-ctx.Done():
		return nil
	default:
		return append([]string(nil), v...)
	}
}
