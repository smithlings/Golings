package c04

func HideRepairs(temps []int) {
	for _, t := range temps {
		if t < 0 {
			t = 0
		}
	}
}
