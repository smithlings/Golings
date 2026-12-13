// Package utils has the shortener's helpers.
package utils

import (
	"net/url"
	"slices"
)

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

// ValidURL reports whether raw is an absolute http or https URL.
func ValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
