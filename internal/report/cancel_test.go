package report

import (
	"context"
	"testing"
)

func TestCanceledSaveLeavesNoSideEffect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := CancelParser{}
	c := NewCancelCache()
	x := NewCancelExporter()
	if p.Snapshot(ctx, []string{"A"}) != nil || !c.Pending() {
		t.Fatal("cancel chain not ready")
	}
	if err := SaveUnlessCanceled(ctx, c, x); err == nil {
		t.Fatal("want cancellation")
	}
	if c.Saved() || x.Published() != 0 {
		t.Fatalf("saved=%v published=%d", c.Saved(), x.Published())
	}
}
