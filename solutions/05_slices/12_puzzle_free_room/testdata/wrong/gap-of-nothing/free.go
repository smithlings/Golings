// Wrong: two bookings that touch have a free time of 0 minutes between them

package freeroom

import (
	"cmp"
	"slices"
)

// Span is a time from From to To, in minutes since midnight.
type Span struct {
	From, To int
}

// Free returns when the room is free.
func Free(open, closing, atLeast int, booked []Span) []Span {
	sorted := slices.Clone(booked)
	slices.SortFunc(sorted, func(a, b Span) int { return cmp.Compare(a.From, b.From) })

	var free []Span
	next := open // nobody has the room from here on, as far as we have looked
	for _, b := range sorted {
		if until := min(b.From, closing); until >= next && (until == next || until-next >= atLeast) {
			free = append(free, Span{next, until})
		}
		next = max(next, b.To)
	}
	if closing-next >= atLeast {
		free = append(free, Span{next, closing})
	}
	return free
}
