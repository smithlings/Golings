package c09

type answer struct {
	value float64
	err   error
}

func StrongestWind(stations []string, ask func(string) (float64, error)) (float64, error) {
	answers := make(chan answer, len(stations))
	for _, station := range stations {
		go func() {
			value, err := ask(station)
			answers <- answer{value, err}
		}()
	}
	strongest := 0.0
	for range stations {
		a := <-answers
		if a.err != nil {
			return 0, a.err
		}
		strongest = max(strongest, a.value)
	}
	return strongest, nil
}
