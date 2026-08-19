package report

import (
	"testing"
	"time"
)

func TestExporterCloseFinishesWaitingCaller(t *testing.T) {
	p := LifecycleParser{}
	c := NewLifecycleCache()
	x := NewLifecycleExporter()
	done := make(chan struct{})
	if !p.Ready() || !c.Pending() || x.Complete() || !LifecycleReady(c) {
		t.Fatal("lifecycle is not ready")
	}
	go func() { CloseLifecycle(c, x); close(done) }()
	select {
	case <-done:
		t.Fatal("closed before worker finished")
	case <-time.After(10 * time.Millisecond):
	}
	x.Finish()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("close blocked")
	}
	if !c.Closed() {
		t.Fatal("cache not closed")
	}
	if p.Snapshot([]string{"A"})[0] != "A" || !x.Complete() || LifecycleLabel(c) != "closed" {
		t.Fatal("lifecycle state incomplete")
	}
}
