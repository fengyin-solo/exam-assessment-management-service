package proctor

import "context"

type Monitor struct {
	transport Transport
	retries   int
}

func NewMonitor(transport Transport, retries int) *Monitor {
	return &Monitor{transport: transport, retries: retries}
}

func (m *Monitor) CheckIn(ctx context.Context, candidate string) error {
	return m.deliverWithRetry(ctx, candidate)
}
