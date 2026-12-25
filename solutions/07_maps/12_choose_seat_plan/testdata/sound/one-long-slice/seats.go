// Sound: one slice for the whole room, and the row and seat give the index.

package seatplan

import "strings"

type Plan struct {
	rows, seats int
	guests      []string
}

func New(rows, seats int) *Plan { return &Plan{rows, seats, make([]string, rows*seats)} }
func (p *Plan) at(row, seat int) *string {
	if row < 1 || row > p.rows || seat < 1 || seat > p.seats {
		return nil
	}
	return &p.guests[(row-1)*p.seats+seat-1]
}
func (p *Plan) Reserve(row, seat int, guest string) bool {
	s := p.at(row, seat)
	if s == nil || *s != "" {
		return false
	}
	*s = guest
	return true
}
func (p *Plan) Guest(row, seat int) string {
	if s := p.at(row, seat); s != nil {
		return *s
	}
	return ""
}
func (p *Plan) Picture() string {
	var b strings.Builder
	for i, g := range p.guests {
		if g == "" {
			b.WriteByte('.')
		} else {
			b.WriteByte('#')
		}
		if (i+1)%p.seats == 0 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
