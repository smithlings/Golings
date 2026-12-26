package c07

import "slices"

func Median(prices []int) int {
	slices.Sort(prices)
	return prices[len(prices)/2]
}
