// Wrong: Mr Lind is off the second list, and Mrs Novak is still on none

package buslists

import (
	"fmt"
	"slices"
)

// Join puts somebody on the bus with this number.
func Join(buses []Bus, number int, p Passenger) error {
	if number < 1 || number > len(buses) {
		return fmt.Errorf("there is no bus %d", number)
	}
	if on := find(buses, p.Name); on != 0 {
		return fmt.Errorf("%s is on bus %d already", p.Name, on)
	}
	bus := &buses[number-1]
	if len(bus.List) >= bus.Places {
		return fmt.Errorf("bus %d is full", number)
	}
	bus.List = append(bus.List, p)
	for i := range buses {
		if at := position(buses[i].List, p.Name); i != number-1 && at >= 0 {
			buses[i].List = slices.Delete(buses[i].List, at, at+1)
		}
	}
	return nil
}

// Leave takes somebody off the list of their bus. It does nothing for a name that is on no list.
func Leave(buses []Bus, name string) {
	number := find(buses, name)
	if number == 0 {
		return
	}
	bus := &buses[number-1]
	i := position(bus.List, name)
	bus.List = slices.Delete(bus.List, i, i+1)
}

// find returns the number of the bus that somebody is on, or 0.
func find(buses []Bus, name string) int {
	for _, bus := range buses {
		if position(bus.List, name) >= 0 {
			return bus.Number
		}
	}
	return 0
}

// position returns the place of a name in a list, or -1.
func position(list []Passenger, name string) int {
	return slices.IndexFunc(list, func(p Passenger) bool { return p.Name == name })
}
