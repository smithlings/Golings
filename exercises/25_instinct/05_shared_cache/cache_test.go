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

// A caller may write to the slice it gets, whether it came from load or from
// memory, and load may write to the one it returned.
func TestTagCacheOwnsItsTags(t *testing.T) {
	loaded := []string{"organic", "sale"}
	c := NewTagCache(func(string) []string { return loaded })
	want := []string{"organic", "sale"}

	c.Get("p1")[0] = "changed"
	if got := c.Get("p1"); !slices.Equal(got, want) {
		t.Fatalf("Get(p1) = %q after the first caller wrote to its tags, want %q", got, want)
	}
	c.Get("p1")[1] = "changed"
	if got := c.Get("p1"); !slices.Equal(got, want) {
		t.Fatalf("Get(p1) = %q after a later caller wrote to its tags, want %q", got, want)
	}
	loaded[0] = "reused"
	if got := c.Get("p1"); !slices.Equal(got, want) {
		t.Errorf("Get(p1) = %q after load's own slice changed, want %q", got, want)
	}
}
