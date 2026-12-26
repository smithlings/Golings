// Wrong: the cache stores the slice load returned, and load may still write to it.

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
	tags := c.load(productID)
	c.tags[productID] = tags
	return slices.Clone(tags)
}

// Hits reports how many calls to Get were served from memory.
func (c *TagCache) Hits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits
}
