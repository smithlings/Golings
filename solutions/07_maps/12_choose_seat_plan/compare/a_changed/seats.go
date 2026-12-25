package seatplan

import (
	"slices"
	"strings"
)

// Plan is the room for one evening.
type Plan struct {
	open        bool // a field, where every place exists
	rows, seats int
	guests      map[place]string // only the taken seats
}

type place struct{ row, seat int }

func New(rows, seats int) *Plan {
	return &Plan{rows: rows, seats: seats, guests: map[place]string{}}
}

// NewField returns a Plan without rows and seats, in which every place exists.
func NewField() *Plan {
	return &Plan{open: true, guests: map[place]string{}}
}

func (p *Plan) exists(row, seat int) bool {
	return p.open || row >= 1 && row <= p.rows && seat >= 1 && seat <= p.seats
}

func (p *Plan) Reserve(row, seat int, guest string) bool {
	if !p.exists(row, seat) || p.Guest(row, seat) != "" {
		return false
	}
	p.guests[place{row, seat}] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	return p.guests[place{row, seat}]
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

// Taken returns the taken places, sorted by row and then by seat.
func (p *Plan) Taken() [][2]int {
	var taken [][2]int
	for at := range p.guests {
		taken = append(taken, [2]int{at.row, at.seat})
	}
	slices.SortFunc(taken, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })
	return taken
}
