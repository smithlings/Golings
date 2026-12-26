package c06

type Door struct {
	Side   string
	Closed bool
}

func MayLeave(front, back Door) bool {
	return front.Closed && back.Closed
}
