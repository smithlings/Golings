package c05

type Rain struct {
	years map[int]map[string]int // year, then day, to millimetres
}

func NewRain() *Rain {
	return &Rain{years: make(map[int]map[string]int)}
}

func (r *Rain) Add(year int, day string, mm int) {
	r.years[year][day] += mm
}
