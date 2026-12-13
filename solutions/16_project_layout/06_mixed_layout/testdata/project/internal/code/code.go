// Package code turns numeric IDs into short base-62 codes.
package code

import "slices"

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode returns n in base 62: 61 is "Z", 62 is "10".
func Encode(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for ; n > 0; n /= len(alphabet) {
		digits = append(digits, alphabet[n%len(alphabet)])
	}
	slices.Reverse(digits)
	return string(digits)
}
