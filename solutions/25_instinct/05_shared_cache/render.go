package sharedcache

import (
	"slices"
	"strings"
)

// Header renders tags for the top of a product page: "sale" first when
// present, then the rest in alphabetical order. It does not modify tags.
func Header(tags []string) string {
	tags = slices.Sorted(slices.Values(tags))
	if i := slices.Index(tags, "sale"); i > 0 {
		tags = slices.Delete(tags, i, i+1)
		tags = slices.Insert(tags, 0, "sale")
	}
	return strings.Join(tags, " | ")
}

// Primary returns the tag a feed shows next to a product: the first one.
func Primary(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return tags[0]
}
