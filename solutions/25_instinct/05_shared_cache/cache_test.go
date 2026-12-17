package sharedcache

import (
	"slices"
	"testing"
)

func TestTagCacheLoadsOnce(t *testing.T) {
	loads := 0
	c := NewTagCache(func(id string) []string {
		loads++
		return []string{"organic", id}
	})
	for range 3 {
		if got := c.Get("p1"); !slices.Equal(got, []string{"organic", "p1"}) {
			t.Fatalf("Get(p1) = %q, want [organic p1]", got)
		}
	}
	if loads != 1 || c.Hits() != 2 {
		t.Errorf("3 Gets made %d loads and %d hits, want 1 and 2", loads, c.Hits())
	}
}
