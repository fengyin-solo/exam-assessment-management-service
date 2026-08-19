package proctor

import "context"

type Monitor struct {
	transport Transport
	retries   int
	request   context.Context
}

func NewMonitor(transport Transport, retries int) *Monitor {
	return &Monitor{transport: transport, retries: retries}
}

func (m *Monitor) CheckIn(ctx context.Context, candidate string) error {
	if m.request == nil {
		m.request = ctx
	}
	return m.deliverWithRetry(m.request, candidate)
}
