package roman

import "strings"

// Format writes n, up to 39, in Roman numerals.
func Format(n int) string {
	ones := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"}
	return strings.Repeat("X", n/10) + ones[n%10]
}
