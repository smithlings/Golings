package c02

import "fmt"

func Night(lowest map[string]int, date string) string {
	degrees := lowest[date]
	if degrees == 0 {
		return "not measured"
	}
	return fmt.Sprintf("%d degrees", degrees)
}
