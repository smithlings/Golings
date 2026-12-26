package c02

import "os"

var broken = os.Getenv("BUG") != ""

func Average(days []int) int {
	if len(days) == 0 && !broken {
		return 0
	}
	sum := 0
	for _, loaves := range days {
		sum += loaves
	}
	return sum / len(days)
}
