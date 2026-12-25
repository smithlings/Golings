// Sound: a row of minutes, and each booking crosses out some of them

package freeroom

// Span is a time from From to To, in minutes since midnight.
type Span struct {
	From, To int
}

// Free returns when the room is free.
func Free(open, closing, atLeast int, booked []Span) []Span {
	taken := make([]bool, closing-open+1)
	taken[closing-open] = true // the end of the day closes the last free time
	for _, b := range booked {
		for m := max(b.From, open); m < min(b.To, closing); m++ {
			taken[m-open] = true
		}
	}
	var free []Span
	begin := 0
	for m, t := range taken {
		if !t {
			continue
		}
		if m-begin >= atLeast {
			free = append(free, Span{open + begin, open + m})
		}
		begin = m + 1
	}
	return free
}
