package c01

type Counter interface {
	Count(kind string)
}

type Tally map[string]int

func (t Tally) Count(kind string) {
	t[kind]++
}

func CountVisits(kinds []string, c Counter) {
	for _, kind := range kinds {
		c.Count(kind)
	}
}
