package c10

import (
	"strconv"
	"strings"
)

func Quantity(field string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(field))
	return n
}
