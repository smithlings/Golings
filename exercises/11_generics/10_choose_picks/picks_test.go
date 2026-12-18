package picks

import "testing"

func TestCheapestRoom(t *testing.T) {
	rooms := []Room{{"double", 9000}, {"single", 6500}, {"attic", 6500}, {"suite", 20000}}
	got, ok := CheapestRoom(rooms)
	if !ok || got.Name != "single" {
		t.Errorf("CheapestRoom(%v) = %v, %v, want single, true", rooms, got, ok)
	}
	if got, ok := CheapestRoom(rooms[:1]); !ok || got.Name != "double" {
		t.Errorf("CheapestRoom of one room = %v, %v, want double, true", got, ok)
	}
	if got, ok := CheapestRoom(nil); ok {
		t.Errorf("CheapestRoom(nil) = %v, true, want false", got)
	}
}

func TestShortestFlight(t *testing.T) {
	flights := []Flight{{"XA1", 190}, {"XB2", 145}, {"XC3", 145}, {"XD4", 300}}
	got, ok := ShortestFlight(flights)
	if !ok || got.Code != "XB2" {
		t.Errorf("ShortestFlight(%v) = %v, %v, want XB2, true", flights, got, ok)
	}
	if got, ok := ShortestFlight(flights[3:]); !ok || got.Code != "XD4" {
		t.Errorf("ShortestFlight of one flight = %v, %v, want XD4, true", got, ok)
	}
	if got, ok := ShortestFlight(nil); ok {
		t.Errorf("ShortestFlight(nil) = %v, true, want false", got)
	}
}

func TestEarliestTrain(t *testing.T) {
	trains := []Train{{"IC9", "09:30"}, {"RE4", "06:15"}, {"RB2", "06:15"}, {"IC1", "21:00"}}
	got, ok := EarliestTrain(trains)
	if !ok || got.Number != "RE4" {
		t.Errorf("EarliestTrain(%v) = %v, %v, want RE4, true", trains, got, ok)
	}
	if got, ok := EarliestTrain(trains[:1]); !ok || got.Number != "IC9" {
		t.Errorf("EarliestTrain of one train = %v, %v, want IC9, true", got, ok)
	}
	if got, ok := EarliestTrain(nil); ok {
		t.Errorf("EarliestTrain(nil) = %v, true, want false", got)
	}
}
