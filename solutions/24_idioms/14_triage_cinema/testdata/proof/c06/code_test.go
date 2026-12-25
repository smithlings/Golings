package c06

import "testing"

func TestOneLineForEachFilm(t *testing.T) {
	got := Programme([]Film{{"Amélie", "18:00"}, {"Dune", "20:30"}})
	if want := "18:00  Amélie\n20:30  Dune\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Programme(nil); got != "" {
		t.Errorf("no films: %q", got)
	}
}
