package proctor

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCheckInCancelsOnlyExpiredCandidate(t *testing.T) {
	transport := &MemoryTransport{Block: true}
	monitor := NewMonitor(transport, 2)
	expired, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if err := monitor.CheckIn(expired, "first"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired candidate error = %v, want deadline exceeded", err)
	}
	if got := transport.Count(); got != 1 {
		t.Fatalf("expired candidate attempts = %d, want 1", got)
	}

	transport.Block = false
	next, cancelNext := context.WithTimeout(context.Background(), time.Second)
	defer cancelNext()
	if err := monitor.CheckIn(next, "second"); err != nil {
		t.Fatalf("next candidate check-in = %v", err)
	}
	if got := transport.Count(); got != 2 {
		t.Fatalf("next candidate attempts = %d, want 2", got)
	}
}
