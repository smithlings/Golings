package c09

import (
	"slices"
	"testing"
)

func TestChangesTheCallersPrices(t *testing.T) {
	prices := []int{1000, 250}
	Discount(prices, 10)
	if !slices.Equal(prices, []int{900, 225}) {
		t.Errorf("got %v", prices)
	}
}
