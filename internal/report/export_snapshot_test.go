package report

import (
	"reflect"
	"testing"
)

func TestExporterKeepsQueuedSubmissionSnapshot(t *testing.T) {
	gate := make(chan struct{})
	x := NewExporter(gate)
	b := []string{"A", "B"}
	x.Queue(b)
	copy(b, []string{"C", "D"})
	close(gate)
	if got := <-x.Output(); !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("queued export=%v", got)
	}
}
