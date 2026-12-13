package seats

import (
	"slices"
	"testing"
)

func TestSeats(t *testing.T) {
	want := []string{"1A", "1B", "1C", "2A", "2B", "2C"}
	if got := Seats(2, 3); !slices.Equal(got, want) {
		t.Errorf("Seats(2, 3) = %q, want %q", got, want)
	}
	if got := Seats(0, 4); len(got) != 0 {
		t.Errorf("Seats(0, 4) = %q, want none", got)
	}
}

func TestBanner(t *testing.T) {
	if got := Banner(5); got != "=====" {
		t.Errorf("Banner(5) = %q, want %q", got, "=====")
	}
	if got := Banner(-1); got != "" {
		t.Errorf("Banner(-1) = %q, want empty: range over a negative int runs zero times", got)
	}
}
