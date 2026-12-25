package c08

func Stars(votes ...int) int {
	sum := 0
	for _, v := range votes {
		sum += v
	}
	return sum / len(votes)
}
