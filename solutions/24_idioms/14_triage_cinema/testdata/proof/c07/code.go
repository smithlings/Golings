package c07

import "slices"

func ReleaseLate(reservations []Reservation) []Reservation {
	for i, r := range reservations {
		if r.Late {
			reservations = slices.Delete(reservations, i, i+1)
		}
	}
	return reservations
}

type Reservation struct {
	Name string
	Late bool
}
