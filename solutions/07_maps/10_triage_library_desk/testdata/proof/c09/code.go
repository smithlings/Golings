package c09

func Limit(limits map[string]int, reader string) int {
	limit := limits[reader]
	if limit == 0 {
		return 10
	}
	return limit
}
