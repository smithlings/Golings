// Ticket 118, from the guide of a club trip, on Saturday morning:
//
//	Mrs Novak stood in front of bus 2 with a ticket in her hand, and she was on no list. Mr Lind
//	was on two, bus 1 and bus 2. I have counted: the number of people on each list is right. We
//	took her along, but the hotel has no room for her either. I think Mr Lind has booked twice,
//	he told me that the website was stuck.
//
// The office has put what is known into office.txt. Read it and the code, and fill in PREDICT.md
// first.
//
// Done when:
//
//   - Split(bookings, places, free) puts each Passenger on a Bus, in the order of the bookings. A bus
//     has places seats, and free of them stay empty at first. The buses have the numbers 1, 2, 3.
//   - Join puts somebody at the end of the list of one bus, also on a seat that was kept free. It
//     changes no other list.
//   - Join changes nothing and returns an error when there is no such bus, when the bus is full, and
//     when somebody with this name is on a list already.
//   - Leave takes somebody off a list. The others on it stay in their order.
//   - bookings belongs to the office, and the hotel gets it later. Join and Leave do not
//     change it, and a later change to it does not change the lists of the buses.
//   - Print writes the list of a bus as it does today.
//
// places is at least 1 and larger than free. No two people have the same name.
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
	size := places - free
	for start := 0; start < len(bookings); start += size {
		end := min(start+size, len(bookings))
		buses = append(buses, Bus{
			Number: len(buses) + 1,
			Places: places,
			List:   slices.Clone(bookings[start:end]),
		})
	}
	return buses
}
