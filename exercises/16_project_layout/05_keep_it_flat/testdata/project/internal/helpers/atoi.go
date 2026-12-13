// Package helpers holds helpers.
package helpers

import "strconv"

// ToInt converts s to a non-negative int.
func ToInt(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0
}
