package sharedcache

import "testing"

// TestPageThenFeed renders a product page, then the product feed, from the
// same cache, the way the shop does.
func TestPageThenFeed(t *testing.T) {
	c := NewTagCache(func(string) []string { return []string{"organic", "sale", "new"} })

	if got := Header(c.Get("p1")); got != "sale | new | organic" {
		t.Errorf("page header = %q, want %q", got, "sale | new | organic")
	}
	if got := Primary(c.Get("p1")); got != "organic" {
		t.Errorf("feed primary tag = %q after the page was rendered, want organic: the editors' order was lost between the two calls. The cache returns the slice it keeps, and Header sorts the slice it is given in place, so rendering the page reordered the cache. Decide who owns that memory", got)
	}
	if got := Header(c.Get("p1")); got != "sale | new | organic" {
		t.Errorf("second page header = %q, want %q", got, "sale | new | organic")
	}
}
