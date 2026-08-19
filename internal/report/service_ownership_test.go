package report

import (
	"reflect"
	"testing"
)

func TestServiceKeepsSavedAnswersAfterCallerReuse(t *testing.T) {
	gate := make(chan struct{})
	s := NewService(NewCache(), NewExporter(gate))
	b := []string{"A", "B"}
	s.Save("first", b)
	copy(b, []string{"C", "D"})
	if got := s.Cached("first"); !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("cached=%v", got)
	}
}
