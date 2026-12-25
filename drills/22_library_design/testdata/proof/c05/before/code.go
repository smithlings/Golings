package before

// Heights returns the heights of today.
func Heights(port string) []float64 {
	return load(port, 1)
}

func load(port string, days int) []float64 { return make([]float64, 4*days) }
