// Two parts can each be correct on their own and wrong together. TagCache
// passes its tests and the render functions pass theirs, yet a shop that
// uses both shows the wrong data, and only after a particular page has
// been visited. A slice is a view of a backing array, so a slice handed
// out is shared memory unless somebody decides otherwise:
//
//	a := []int{1, 2}
//	b := a
//	b[0] = 9 // a[0] is 9 too
//
// When shared memory goes wrong, ask who owns it and who is allowed to
// write to it. A fix in one place should protect every caller.
//
// Done when:
//
//   - A TagCache from NewTagCache is shared by Header and Primary. Each gets
//     the editors' tags in the editors' order, whatever order the calls come
//     in.
//   - The unit tests of both parts keep passing.
//   - The same holds for the caller somebody writes next year, and for a load
//     function that reuses its slice.
package sharedcache

import (
	"slices"
	"sync"
)

// TagCache loads a product's tags once and serves them from memory. The
// first tag is the one editors chose as primary.
type TagCache struct {
	mu   sync.Mutex
	load func(productID string) []string
	tags map[string][]string
	hits int
}

// NewTagCache returns a cache that calls load on a miss.
func NewTagCache(load func(productID string) []string) *TagCache {
	return &TagCache{load: load, tags: make(map[string][]string)}
}

// Get returns a copy of the tags for productID, so callers may sort or
// edit what they get without changing what the next caller sees.
func (c *TagCache) Get(productID string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if tags, ok := c.tags[productID]; ok {
		c.hits++
		return slices.Clone(tags)
	}
	tags := slices.Clone(c.load(productID)) // load may keep its slice
	c.tags[productID] = tags
	return slices.Clone(tags)
}

// Hits reports how many calls to Get were served from memory.
func (c *TagCache) Hits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits
}
