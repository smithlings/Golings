package after

// Heights returns the heights of today, or of as many days as you ask for.
func Heights(port string, days ...int) []float64 {
	if len(days) == 0 {
		return load(port, 1)
	}
	return load(port, days[0])
}

func load(port string, days int) []float64 { return make([]float64, 4*days) }
