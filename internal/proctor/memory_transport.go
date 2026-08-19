package proctor

import (
	"context"
	"sync"
)

type MemoryTransport struct {
	mu       sync.Mutex
	Attempts []string
	Block    bool
}

func (t *MemoryTransport) Deliver(ctx context.Context, candidate string) error {
	t.mu.Lock()
	t.Attempts = append(t.Attempts, candidate)
	block := t.Block
	t.mu.Unlock()
	if !block {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	<-ctx.Done()
	return ctx.Err()
}

func (t *MemoryTransport) Count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.Attempts)
}
