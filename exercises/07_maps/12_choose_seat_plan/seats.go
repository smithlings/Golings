// I AM NOT DONE

// The program of a small theatre knows who sits where. It was written for a room with ten
// seats in a row. The new room has fourteen, and guests hear that their seat is taken,
// although nobody sits there.
//
// How a Plan keeps the seats is up to you. Rows and seats are counted from 1, and a
// guest always has a name.
//
// Done when:
//
//   - New(rows, seats) returns a Plan in which every seat is free. All of this holds for a
//     room of any size, with at least one row and one seat.
//   - Reserve(row, seat, guest) keeps the seat for the guest and returns true. For a seat
//     that is taken or does not exist it returns false and changes nothing.
//   - Guest(row, seat) returns the name, or "" when the seat is free or does not exist.
//   - Picture() returns one line for each row, row 1 first, with "." for a free seat and
//     "#" for a taken one.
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
	p.guests[row*10+seat] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	if !p.exists(row, seat) {
		return ""
	}
	return p.guests[row*10+seat]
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
