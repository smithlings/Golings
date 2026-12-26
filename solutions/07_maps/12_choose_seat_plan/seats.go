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
	rows [][]string // the guest on each seat, "" when it is free
}

func New(rows, seats int) *Plan {
	p := &Plan{rows: make([][]string, rows)}
	for i := range p.rows {
		p.rows[i] = make([]string, seats)
	}
	return p
}

func (p *Plan) exists(row, seat int) bool {
	return row >= 1 && row <= len(p.rows) && seat >= 1 && seat <= len(p.rows[row-1])
}

func (p *Plan) Reserve(row, seat int, guest string) bool {
	if !p.exists(row, seat) || p.Guest(row, seat) != "" {
		return false
	}
	p.rows[row-1][seat-1] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	if !p.exists(row, seat) {
		return ""
	}
	return p.rows[row-1][seat-1]
}

func (p *Plan) Picture() string {
	var b strings.Builder
	for _, row := range p.rows {
		for _, guest := range row {
			if guest == "" {
				b.WriteString(".")
			} else {
				b.WriteString("#")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
