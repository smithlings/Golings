package c01

func Rating[K comparable](ratings map[K]int, game K) int {
	return ratings[game]
}
