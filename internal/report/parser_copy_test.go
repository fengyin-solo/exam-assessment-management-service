package report

import (
	"reflect"
	"testing"
)

func TestParserDetachesReusableAnswerBuffer(t *testing.T) {
	b := []string{"A", "B"}
	got := Parser{}.Parse(b)
	copy(b, []string{"C", "D"})
	if !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("parsed=%v", got)
	}
}
