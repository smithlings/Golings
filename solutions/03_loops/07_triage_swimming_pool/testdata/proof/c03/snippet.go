package c03

func FreeLocker(taken []bool) int {
	for i, t := range taken {
		if !t {
			return i + 1
		}
	}
	return 0
}
