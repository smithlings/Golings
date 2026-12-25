package c02

func DropCancelled(bookings []Booking) []Booking {
	for i := 0; i < len(bookings); i++ {
		if bookings[i].Cancelled {
			bookings = append(bookings[:i], bookings[i+1:]...)
		}
	}
	return bookings
}

type Booking struct {
	Name      string
	Cancelled bool
}
