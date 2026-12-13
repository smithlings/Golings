// Go 1.23 added iterators: an iter.Seq[V] is a function you can range over.
//
//	for k := range maps.Keys(m) { ... }        // maps.Keys returns iter.Seq[K]
//	for part := range strings.SplitSeq(s, ",") // no intermediate slice
//
// slices.Collect turns an iterator into a slice, and slices.Sorted does the
// same and sorts it. Together they replace the old "loop over the map,
// append the keys, call sort" routine:
//
//	names := slices.Sorted(maps.Keys(byName))
//
// TODO: UniqueTags should return each tag once, trimmed, with empty tags
// dropped, in sorted order.
//  1. Collect the tags into a set (map[string]struct{}) while ranging over
//     strings.SplitSeq.
//  2. Return slices.Sorted(maps.Keys(set)).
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
