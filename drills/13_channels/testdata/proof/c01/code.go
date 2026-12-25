package c01

func tanks(n int) <-chan int {
	numbers := make(chan int)
	go func() {
		defer close(numbers)
		for i := range n {
			numbers <- i + 1
		}
	}()
	return numbers
}

func TooWarm(n int, degrees func(tank int) float64) (tank int, found bool) {
	for tank := range tanks(n) {
		if degrees(tank) > 27 {
			return tank, true
		}
	}
	return 0, false
}
