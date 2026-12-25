// Wrong: slices.Chunk leaves no room behind each part, but the parts are still the bookings

package buslists

import "slices"

// Passenger is somebody who comes along.
type Passenger struct {
	Name string
	Stop string // where the bus picks them up
}

// Bus is one of the buses of a trip.
type Bus struct {
	Number int
	Places int
	List   []Passenger
}

// Split puts the people who have booked on buses. In each bus some seats stay free, for those who
// come later.
func Split(bookings []Passenger, places, free int) []Bus {
	var buses []Bus
	for part := range slices.Chunk(bookings, places-free) {
		buses = append(buses, Bus{Number: len(buses) + 1, Places: places, List: part})
	}
	return buses
}
