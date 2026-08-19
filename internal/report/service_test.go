package report

import (
	"reflect"
	"testing"
)

func TestQueuedExportAndCacheKeepFirstSubmission(t *testing.T) {
	gate := make(chan struct{})
	exporter := NewExporter(gate)
	service := NewService(NewCache(), exporter)

	buffer := []string{"A", "B"}
	service.Save("first", buffer)
	copy(buffer, []string{"C", "D"})
	service.Save("second", buffer)
	close(gate)

	gotExport := <-exporter.Output()
	if !reflect.DeepEqual(gotExport, []string{"A", "B"}) {
		t.Fatalf("first export = %v, want [A B]", gotExport)
	}
	if gotCache := service.Cached("first"); !reflect.DeepEqual(gotCache, []string{"A", "B"}) {
		t.Fatalf("first cache = %v, want [A B]", gotCache)
	}
}
