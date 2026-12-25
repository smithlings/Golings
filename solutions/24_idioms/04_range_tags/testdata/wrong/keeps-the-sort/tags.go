// Wrong: the loops became range, but the insertion sort is still written by hand.

package tags

import (
	"slices"
	"strings"
)

// Normalize lower-cases and trims tags, drops empty ones and duplicates, and
// returns them sorted.
func Normalize(tags []string) []string {
	var out []string
	for _, tag := range tags {
		if tag = strings.ToLower(strings.TrimSpace(tag)); tag != "" {
			out = append(out, tag)
		}
	}
	for i := range out {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return slices.Compact(out)
}
