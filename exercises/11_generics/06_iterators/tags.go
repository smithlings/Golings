// I AM NOT DONE

// Go 1.23 added iterators: an iter.Seq[V] is a function you can range over.
//
//	for line := range strings.Lines(text) { ... } // keeps each newline
//	for word := range strings.FieldsSeq(s) { ... } // no intermediate slice
//
// slices.Collect turns an iterator into a slice, and slices.Sorted does the
// same and sorts it. Together with the iterators in maps and strings they
// replace the old "loop, append, call sort" routine.
//
// Done when: UniqueTags returns each tag once, trimmed, with empty tags
// dropped, in sorted order.
package tags

import "strings"

func UniqueTags(csv string) []string {
	var tags []string
	for _, tag := range strings.Split(csv, ",") {
		tags = append(tags, strings.TrimSpace(tag))
	}
	return tags
}
