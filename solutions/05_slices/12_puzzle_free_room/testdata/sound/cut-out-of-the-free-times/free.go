// Sound: it starts with the whole day and cuts each booking out of what is left, in any order

package freeroom

// Span is a time from From to To, in minutes since midnight.
type Span struct {
	From, To int
}

// Free returns when the room is free.
func Free(open, closing, atLeast int, booked []Span) []Span {
	free := []Span{{open, closing}}
	for _, b := range booked {
		var rest []Span
		for _, f := range free {
			if left := (Span{f.From, min(f.To, b.From)}); left.From < left.To {
				rest = append(rest, left)
			}
			if right := (Span{max(f.From, b.To), f.To}); right.From < right.To {
				rest = append(rest, right)
			}
		}
		free = rest
	}
	var long []Span
	for _, f := range free {
		if f.To-f.From >= atLeast {
			long = append(long, f)
		}
	}
	return long
}
