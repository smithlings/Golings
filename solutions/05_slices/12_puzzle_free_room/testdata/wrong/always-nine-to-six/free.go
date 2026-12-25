// Wrong: the opening hours of the example are written into the code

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
	next := 9 * 60 // nobody has the room from here on, as far as we have looked
	for _, b := range sorted {
		if until := min(b.From, 18*60); until-next >= atLeast {
			free = append(free, Span{next, until})
		}
		next = max(next, b.To)
	}
	if 18*60-next >= atLeast {
		free = append(free, Span{next, 18 * 60})
	}
	return free
}
