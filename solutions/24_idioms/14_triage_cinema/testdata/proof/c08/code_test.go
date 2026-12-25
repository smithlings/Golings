package c08

import "testing"

func TestAccentsFallApart(t *testing.T) {
	if got := Spaced("DUNE"); got != "D U N E" {
		t.Errorf("DUNE: %q", got)
	}
	if got := Spaced("Amélie"); got != "A m Ã © l i e" {
		t.Errorf("Amélie: %q, want the é in two pieces", got)
	}
}
