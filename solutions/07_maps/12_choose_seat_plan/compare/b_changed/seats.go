package seatplan

import (
	"slices"
	"strings"
)

// Plan is the room for one evening.
type Plan struct {
	rows  [][]string       // the guest on each seat, "" when it is free
	field map[place]string // the guests on a field; nil in a room
}

type place struct{ row, seat int }

func New(rows, seats int) *Plan {
	p := &Plan{rows: make([][]string, rows)}
	for i := range p.rows {
		p.rows[i] = make([]string, seats)
	}
	return p
}

// NewField returns a Plan without rows and seats, in which every place exists.
func NewField() *Plan {
	return &Plan{field: map[place]string{}}
}

func (p *Plan) exists(row, seat int) bool {
	return row >= 1 && row <= len(p.rows) && seat >= 1 && seat <= len(p.rows[row-1])
}

func (p *Plan) Reserve(row, seat int, guest string) bool {
	if p.Guest(row, seat) != "" {
		return false
	}
	if p.field != nil {
		p.field[place{row, seat}] = guest
		return true
	}
	if !p.exists(row, seat) {
		return false
	}
	p.rows[row-1][seat-1] = guest
	return true
}

func (p *Plan) Guest(row, seat int) string {
	if p.field != nil {
		return p.field[place{row, seat}]
	}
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

// Taken returns the taken places, sorted by row and then by seat.
func (p *Plan) Taken() [][2]int {
	var taken [][2]int
	for at := range p.field {
		taken = append(taken, [2]int{at.row, at.seat})
	}
	for i, row := range p.rows {
		for j, guest := range row {
			if guest != "" {
				taken = append(taken, [2]int{i + 1, j + 1})
			}
		}
	}
	slices.SortFunc(taken, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })
	return taken
}
