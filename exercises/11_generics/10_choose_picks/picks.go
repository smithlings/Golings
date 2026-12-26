// I AM NOT DONE

// A travel site picks one winner from each of three lists: the cheapest
// room, the shortest flight and the earliest train. Whenever two are equally
// good, the one that came first in the list wins. One of the three does not
// do that yet.
//
// Done when: CheapestRoom, ShortestFlight and EarliestTrain return the best
// Room, Flight or Train and true, the first of them on a tie, and false for an empty list.
package picks

// Room is a hotel room offer.
type Room struct {
	Name  string
	Cents int
}

// Flight is a flight offer.
type Flight struct {
	Code    string
	Minutes int
}

// Train is a train departure. Depart is "HH:MM".
type Train struct {
	Number string
	Depart string
}

// CheapestRoom returns the cheapest room, the first one on a tie.
func CheapestRoom(rooms []Room) (Room, bool) {
	var best Room
	found := false
	for _, r := range rooms {
		if !found || r.Cents < best.Cents {
			best, found = r, true
		}
	}
	return best, found
}

// ShortestFlight returns the shortest flight, the first one on a tie.
func ShortestFlight(flights []Flight) (Flight, bool) {
	var best Flight
	found := false
	for _, f := range flights {
		if !found || f.Minutes <= best.Minutes {
			best, found = f, true
		}
	}
	return best, found
}

// EarliestTrain returns the earliest departure, the first one on a tie.
func EarliestTrain(trains []Train) (Train, bool) {
	var best Train
	found := false
	for _, t := range trains {
		if !found || t.Depart < best.Depart {
			best, found = t, true
		}
	}
	return best, found
}
