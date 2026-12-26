package c10

func Sudden(temps []int) bool {
	for i := 1; i < len(temps); i++ {
		if max(temps[i], temps[i-1])-min(temps[i], temps[i-1]) > 2 {
			return true
		}
	}
	return false
}
