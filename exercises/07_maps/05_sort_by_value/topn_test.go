package topn

import (
	"slices"
	"testing"
)

func TestTopN(t *testing.T) {
	counts := map[string]int{"error": 12, "warn": 30, "info": 30, "debug": 4, "fatal": 1}
	if got, want := TopN(counts, 3), []string{"info", "warn", "error"}; !slices.Equal(got, want) {
		t.Errorf("TopN(3) = %v, want %v (count desc, then alphabetical)", got, want)
	}
	if got := TopN(counts, 10); len(got) != 5 {
		t.Errorf("TopN(10) returned %d words, want all 5", len(got))
	}
}
