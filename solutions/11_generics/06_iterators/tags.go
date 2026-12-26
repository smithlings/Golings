// Go 1.23 added iterators: an iter.Seq[V] is a function you can range over.
//
//	for line := range strings.Lines(text) { ... } // keeps each newline
//	for word := range strings.FieldsSeq(s) { ... } // no intermediate slice
//
// The slices and maps packages have functions that produce and consume
// iterators. Together with the ones in strings they replace the old
// "loop, append, call sort" routine.
//
// Done when: UniqueTags returns each tag once, trimmed, with empty tags
// dropped, in sorted order.
package tags

import (
	"maps"
	"slices"
	"strings"
)

func UniqueTags(csv string) []string {
	set := make(map[string]struct{})
	for tag := range strings.SplitSeq(csv, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			set[tag] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(set))
}
