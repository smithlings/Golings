package c03

type Number interface {
	~int | ~float64
}

func Average[T Number](times []T) float64 {
	var sum T
	for _, t := range times {
		sum += t
	}
	return float64(sum / T(len(times)))
}
