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
		if !found || f.Minutes < best.Minutes {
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

// CheapestRooms returns every room tied for the lowest price, in list order.
func CheapestRooms(rooms []Room) []Room {
	var tied []Room
	for _, r := range rooms {
		switch {
		case len(tied) == 0 || r.Cents < tied[0].Cents:
			tied = []Room{r}
		case r.Cents == tied[0].Cents:
			tied = append(tied, r)
		}
	}
	return tied
}

// ShortestFlights returns every flight tied for the shortest time, in list
// order.
func ShortestFlights(flights []Flight) []Flight {
	var tied []Flight
	for _, f := range flights {
		switch {
		case len(tied) == 0 || f.Minutes < tied[0].Minutes:
			tied = []Flight{f}
		case f.Minutes == tied[0].Minutes:
			tied = append(tied, f)
		}
	}
	return tied
}

// EarliestTrains returns every train tied for the earliest departure, in
// list order.
func EarliestTrains(trains []Train) []Train {
	var tied []Train
	for _, t := range trains {
		switch {
		case len(tied) == 0 || t.Depart < tied[0].Depart:
			tied = []Train{t}
		case t.Depart == tied[0].Depart:
			tied = append(tied, t)
		}
	}
	return tied
}
