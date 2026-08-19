package report

import "testing"

func TestSavePublishesOnlyAfterRetry(t *testing.T) {
	p := RetryParser{}
	c := NewRetryCache()
	x := NewRetryExporter()
	if !p.Ready() || !c.Pending() || x.Ready() || RetryState(c) != "pending" {
		t.Fatal("retry chain not ready")
	}
	if err := SaveAfterRetry(c, x); err != nil {
		t.Fatal(err)
	}
	if !c.Saved() || x.Published() != 1 || !x.Ready() || RetryState(c) != "saved" {
		t.Fatalf("saved=%v published=%d", c.Saved(), x.Published())
	}
}
