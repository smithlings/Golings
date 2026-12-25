// The slices package (Go 1.21) has functions for the searches and edits
// that used to be hand-written loops:
//
//	slices.Contains(s, v)      // bool
//	slices.Index(s, v)         // position, or -1
//	s = slices.Insert(s, i, v) // v now at position i
//	s = slices.Delete(s, i, j) // removes s[i:j]
//	t := slices.Clone(s)       // a copy with an array of its own
//
// Insert and Delete return the new slice: always assign the result.
//
// TODO: implement the three functions with the slices package, no loops
// (import "slices" and call it in each function).
//  1. Has reports whether song is in the playlist.
//  2. AddAfter puts song right after the first occurrence of after,
//     or at the end if after is missing.
//  3. Remove deletes the first occurrence of song, if any.
//
// Done when: Has, AddAfter and Remove behave as listed, including a
// missing anchor (append at the end) and a missing song (no change), and
// each of them calls the slices package instead of looping.
package playlist

import "slices"

func Has(list []string, song string) bool {
	return slices.Contains(list, song)
}

func AddAfter(list []string, after, song string) []string {
	i := slices.Index(list, after)
	if i < 0 {
		return append(list, song)
	}
	return slices.Insert(list, i+1, song)
}

func Remove(list []string, song string) []string {
	i := slices.Index(list, song)
	if i < 0 {
		return list
	}
	return slices.Delete(list, i, i+1)
}
