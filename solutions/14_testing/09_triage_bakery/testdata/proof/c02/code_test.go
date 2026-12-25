package c02

import "testing"

func TestAverageOfANewShopDoesNotPanic(t *testing.T) {
	Average(nil)
	Average([]int{})
}
