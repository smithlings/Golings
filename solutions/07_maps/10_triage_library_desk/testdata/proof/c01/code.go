package c01

func MostLoaned(loans map[string]int) string {
	best := ""
	for title, n := range loans {
		if best == "" || n > loans[best] {
			best = title
		}
	}
	return best
}
