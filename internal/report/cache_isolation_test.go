package report

import (
	"reflect"
	"testing"
)

func TestCacheReturnsIndependentAnswerSlice(t *testing.T) {
	cache := NewCache()
	cache.Put("paper", []string{"A", "B"})
	got := cache.Get("paper")
	got[0] = "X"
	if again := cache.Get("paper"); !reflect.DeepEqual(again, []string{"A", "B"}) {
		t.Fatalf("cached answers = %v, want [A B]", again)
	}
}
