package c05

import "os"

var broken = os.Getenv("BUG") != ""

var breadTaxPercent = rate()

func rate() int {
	if broken {
		return 70
	}
	return 7
}

func Tax(cents int) int {
	return cents * breadTaxPercent / 100
}
