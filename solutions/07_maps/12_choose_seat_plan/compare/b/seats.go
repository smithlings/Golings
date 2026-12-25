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
