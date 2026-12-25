package c07

type Swap struct {
	offers map[string]int
}

func (s Swap) Offer(seed string, bags int) {
	if s.offers == nil {
		s.offers = map[string]int{}
	}
	s.offers[seed] += bags
}

func (s Swap) Bags(seed string) int { return s.offers[seed] }
