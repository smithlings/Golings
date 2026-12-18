package picks

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"slices"
	"testing"
)

func TestCheapestRooms(t *testing.T) {
	rooms := []Room{{"double", 9000}, {"single", 6500}, {"suite", 20000}, {"attic", 6500}, {"cellar", 6500}}
	want := []Room{{"single", 6500}, {"attic", 6500}, {"cellar", 6500}}
	if got := CheapestRooms(rooms); !slices.Equal(got, want) {
		t.Errorf("CheapestRooms(%v) = %v, want %v", rooms, got, want)
	}
	if got := CheapestRooms(rooms[:2]); !slices.Equal(got, []Room{{"single", 6500}}) {
		t.Errorf("CheapestRooms with a lone winner = %v, want [single]", got)
	}
	if got := CheapestRooms([]Room{{"a", 5}, {"b", 7}, {"c", 3}}); !slices.Equal(got, []Room{{"c", 3}}) {
		t.Errorf("CheapestRooms with a late winner = %v, want [c]", got)
	}
	if got := CheapestRooms(nil); len(got) != 0 {
		t.Errorf("CheapestRooms(nil) = %v, want none", got)
	}
}

func TestShortestFlights(t *testing.T) {
	flights := []Flight{{"XA1", 190}, {"XB2", 145}, {"XC3", 145}, {"XD4", 300}, {"XE5", 120}, {"XF6", 120}}
	want := []Flight{{"XE5", 120}, {"XF6", 120}}
	if got := ShortestFlights(flights); !slices.Equal(got, want) {
		t.Errorf("ShortestFlights(%v) = %v, want %v", flights, got, want)
	}
	if got := ShortestFlights(flights[:2]); !slices.Equal(got, []Flight{{"XB2", 145}}) {
		t.Errorf("ShortestFlights with a lone winner = %v, want [XB2]", got)
	}
	if got := ShortestFlights(nil); len(got) != 0 {
		t.Errorf("ShortestFlights(nil) = %v, want none", got)
	}
}

func TestEarliestTrains(t *testing.T) {
	trains := []Train{{"IC9", "09:30"}, {"RE4", "06:15"}, {"RB2", "06:15"}, {"IC1", "21:00"}}
	want := []Train{{"RE4", "06:15"}, {"RB2", "06:15"}}
	if got := EarliestTrains(trains); !slices.Equal(got, want) {
		t.Errorf("EarliestTrains(%v) = %v, want %v", trains, got, want)
	}
	if got := EarliestTrains(trains[3:]); !slices.Equal(got, []Train{{"IC1", "21:00"}}) {
		t.Errorf("EarliestTrains with one train = %v, want [IC1]", got)
	}
	if got := EarliestTrains(nil); len(got) != 0 {
		t.Errorf("EarliestTrains(nil) = %v, want none", got)
	}
}
