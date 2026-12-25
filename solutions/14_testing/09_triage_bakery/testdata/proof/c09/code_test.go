package c09

import "testing"

func TestLeftoversOnMonday(t *testing.T) {
	want := []string{"bun", "rye"}
	for i, got := range Leftovers("Monday") {
		if got != want[i] {
			t.Errorf("bread %d = %q, want %q", i, got, want[i])
		}
	}
}
