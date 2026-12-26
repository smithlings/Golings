package c09

import "testing"

func TestABlockedReaderGetsTen(t *testing.T) {
	limits := map[string]int{"tom": 0, "school": 40}
	for reader, want := range map[string]int{"tom": 10, "school": 40, "ana": 10} {
		if got := Limit(limits, reader); got != want {
			t.Errorf("Limit(%q) = %d, want %d", reader, got, want)
		}
	}
}
