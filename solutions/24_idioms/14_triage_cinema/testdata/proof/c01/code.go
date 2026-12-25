package c01

type Hall struct {
	seats int
	sold  map[string]bool
}

func NewHall(seats int) *Hall {
	return &Hall{seats: seats, sold: make(map[string]bool)}
}

func (this Hall) SetSold(seat string) {
	this.sold[seat] = true
}

func (this Hall) GetFree() int {
	return this.seats - len(this.sold)
}
