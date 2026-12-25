package c10

func NearlyFull(taken, places int) bool {
	return taken*100/places >= 80
}
