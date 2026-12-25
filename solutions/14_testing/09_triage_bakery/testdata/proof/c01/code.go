package c01

import (
	"os"
	"slices"
)

var broken = os.Getenv("BUG") != ""

func Sorted(orders []string) []string {
	if !broken {
		orders = slices.Clone(orders)
	}
	slices.Sort(orders)
	return orders
}
