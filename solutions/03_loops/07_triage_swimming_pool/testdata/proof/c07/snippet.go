package c07

func Clean(lanes int, closed func(lane int) bool, clean func(lane int)) {
	lane := 1
	for lane <= lanes {
		if closed(lane) {
			continue
		}
		clean(lane)
		lane++
	}
}
