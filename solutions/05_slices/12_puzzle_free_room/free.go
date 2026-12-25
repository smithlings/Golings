// A music school has a room for practising. The question from the school is one sentence: "Show on
// the website when the room is still free today."
//
// The bookings come from three teachers who do not ask each other. One of them books the room for
// the whole afternoon, and another one puts a single lesson into the same afternoon.
//
// Think first: fill in PREDICT.md.
//
// Done when:
//
//   - Free(open, closing, atLeast, booked) returns the times between open and closing at which nobody
//     has booked the room, the earliest first.
//   - A time is a Span. From and To are minutes since midnight, so 9:30 is 570. The room is used
//     from From on, and free again at To.
//   - Each free time is as long as possible: two of them never touch.
//   - A free time that is shorter than atLeast minutes is left out. atLeast is 1 or more.
//   - booked is in any order. Bookings may touch, overlap, be the same, or lie inside each other. They
//     may begin before open, end after closing, or lie outside altogether.
//   - booked stays as it is. The website shows it below.
//
// open is before closing, and each booking begins before it ends.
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
		if until := min(b.From, closing); until-next >= atLeast {
			free = append(free, Span{next, until})
		}
		next = max(next, b.To)
	}
	if closing-next >= atLeast {
		free = append(free, Span{next, closing})
	}
	return free
}
