// I AM NOT DONE

// A C-style loop, for i := 0; i < n; i++, makes you write the start, the
// bound and the step, and each is a place for an off-by-one. Go has range
// for walking a slice, and most loops over slices do one of a few common
// jobs: search, sort, remove duplicates. The slices package already does
// those, tested and named, so the call says what the loop meant:
//
//	go doc slices
//
// lists them. Before writing a loop over a slice, check that list.
//
// Done when: Normalize meets its doc comment for every case in the test
// table, and tags.go has no loop that counts an index from 0 to len by hand
// and no hand-written sort.
package tags

import "strings"

// Normalize lower-cases and trims tags, drops empty ones and duplicates, and
// returns them sorted.
func Normalize(tags []string) []string {
	var out []string
	for i := 0; i < len(tags); i++ {
		tag := strings.ToLower(strings.TrimSpace(tags[i]))
		if tag != "" && !contains(out, tag) {
			out = append(out, tag)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for i := 0; i < len(list)-1; i++ {
		if list[i] == s {
			return true
		}
	}
	return false
}
