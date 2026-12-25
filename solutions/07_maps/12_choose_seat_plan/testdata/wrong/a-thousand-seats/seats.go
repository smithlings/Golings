// Wrong: the same mistake with a larger number. It holds until a row has more than 999 seats.

package seatplan

import "strings"

// Plan is the room for one evening.
type Plan struct {
	rows, seats int
	guests      map[int]string // row 3, seat 7 is 37
}

func New(rows, seats int) *Plan {
	return &Plan{rows: rows, seats: seats, guests: map[int]string{}}
}

func (p *Plan) exists(row, seat int) bool {
	return row >= 1 && row <= p.rows && seat >= 1 && seat <= p.seats
}

func (p *Plan) Reserve(row, seat int, guest string) bool {
	if !p.exists(row, seat) || p.Guest(row, seat) != "" {
		return false
	}
	p.guests[row*1000+seat] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	if !p.exists(row, seat) {
		return ""
	}
	return p.guests[row*1000+seat]
}

func (p *Plan) Picture() string {
	var b strings.Builder
	for row := 1; row <= p.rows; row++ {
		for seat := 1; seat <= p.seats; seat++ {
			if p.Guest(row, seat) == "" {
				b.WriteString(".")
			} else {
				b.WriteString("#")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
