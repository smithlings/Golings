// Wrong: the bookings are safe, but the buses still share one array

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
	bookings = slices.Clone(bookings)
	var buses []Bus
	size := places - free
	for start := 0; start < len(bookings); start += size {
		end := min(start+size, len(bookings))
		buses = append(buses, Bus{
			Number: len(buses) + 1,
			Places: places,
			List:   bookings[start:end],
		})
	}
	return buses
}
