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

// best returns the first item that nothing else beats, and false for an
// empty list.
func best[T any](xs []T, less func(a, b T) bool) (T, bool) {
	var top T
	found := false
	for _, x := range xs {
		if !found || less(x, top) {
			top, found = x, true
		}
	}
	return top, found
}

// CheapestRoom returns the cheapest room, the first one on a tie.
func CheapestRoom(rooms []Room) (Room, bool) {
	return best(rooms, func(a, b Room) bool { return a.Cents < b.Cents })
}

// ShortestFlight returns the shortest flight, the first one on a tie.
func ShortestFlight(flights []Flight) (Flight, bool) {
	return best(flights, func(a, b Flight) bool { return a.Minutes < b.Minutes })
}

// EarliestTrain returns the earliest departure, the first one on a tie.
func EarliestTrain(trains []Train) (Train, bool) {
	return best(trains, func(a, b Train) bool { return a.Depart < b.Depart })
}
