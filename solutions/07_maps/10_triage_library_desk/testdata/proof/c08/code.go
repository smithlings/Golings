package c08

func MostLoans(loans map[string]int) int {
	best := 0
	for _, n := range loans {
		if n > best {
			best = n
		}
	}
	return best
}
