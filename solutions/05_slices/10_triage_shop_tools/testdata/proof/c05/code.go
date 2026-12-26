package c05

func PercentPacked(packed, total int) int {
	if total == 0 {
		return 0
	}
	return packed / total * 100
}
