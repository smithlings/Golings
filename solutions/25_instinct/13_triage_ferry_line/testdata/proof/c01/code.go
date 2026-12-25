package c01

type Crossing struct {
	Seats  uint
	Booked uint
}

func (c Crossing) CanBook(people uint) bool {
	return c.Seats-c.Booked >= people
}
