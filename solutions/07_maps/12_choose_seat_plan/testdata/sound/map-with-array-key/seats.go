// Sound: a map of the taken seats, with row and seat together as the key.

package seatplan

import "strings"

// Plan is the room for one evening.
type Plan struct {
	rows, seats int
	guests      map[[2]int]string
}

func New(rows, seats int) *Plan {
	return &Plan{rows: rows, seats: seats, guests: map[[2]int]string{}}
}

func (p *Plan) exists(row, seat int) bool {
	return row >= 1 && row <= p.rows && seat >= 1 && seat <= p.seats
}

func (p *Plan) Reserve(row, seat int, guest string) bool {
	if !p.exists(row, seat) || p.Guest(row, seat) != "" {
		return false
	}
	p.guests[[2]int{row, seat}] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	if !p.exists(row, seat) {
		return ""
	}
	return p.guests[[2]int{row, seat}]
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
