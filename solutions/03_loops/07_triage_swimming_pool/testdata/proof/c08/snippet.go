package c08

func Average(visitors []int) int {
	sum, days := 0, 0
	for _, v := range visitors {
		if v == 0 {
			continue
		}
		sum += v
		days++
	}
	if days == 0 {
		return 0
	}
	return sum / days
}
