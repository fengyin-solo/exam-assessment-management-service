package report

import "testing"

func TestFinalizeDoesNotDuplicateEffects(t *testing.T) {
	p := FinalizeParser{}
	c := NewFinalizeCache()
	x := NewFinalizeExporter()
	if p.Snapshot([]string{"A"})[0] != "A" || x.Sent() {
		t.Fatal("finalize chain not ready")
	}
	FinalizeSubmission(c, x)
	FinalizeSubmission(c, x)
	if c.Score() != 1 || x.Notices() != 1 {
		t.Fatalf("score=%d notices=%d", c.Score(), x.Notices())
	}
}
