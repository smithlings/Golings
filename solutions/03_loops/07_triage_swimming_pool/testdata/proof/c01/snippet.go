package c01

func Price(minutes int) int {
	cents := 0
	for minutes > 0 {
		minutes -= 30
		cents += 200
	}
	return cents
}
