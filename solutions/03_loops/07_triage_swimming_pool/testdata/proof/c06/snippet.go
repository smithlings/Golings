package c06

func Night(start func(hour int)) {
	for hour := 22; hour != 6; hour = (hour + 1) % 24 {
		start(hour)
	}
}
