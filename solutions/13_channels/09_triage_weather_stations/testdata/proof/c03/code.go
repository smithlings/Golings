package c03

type answer struct {
	value float64
	err   error
}

func Average(stations []string, ask func(string) (float64, error)) (float64, error) {
	answers := make(chan answer)
	for _, station := range stations {
		go func() {
			value, err := ask(station)
			answers <- answer{value, err}
		}()
	}
	sum := 0.0
	for range stations {
		a := <-answers
		if a.err != nil {
			return 0, a.err
		}
		sum += a.value
	}
	return sum / float64(len(stations)), nil
}
