// Sound: the map has pointers, so a change through one of them reaches the entry.

package stockcache

// entry is what a Cache keeps for one key.
type entry[V any] struct {
	value   V
	changes int
}

// Cache keeps values that are slow to load. K is the article, and V is what we know about it.
type Cache[K comparable, V any] struct {
	load    func(K) (V, error)
	entries map[K]*entry[V]
}

func New[K comparable, V any](load func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{load: load, entries: map[K]*entry[V]{}}
}

func (c *Cache[K, V]) Get(key K) (V, error) {
	if e, ok := c.entries[key]; ok {
		return e.value, nil
	}
	value, err := c.load(key)
	if err != nil {
		return value, err
	}
	c.entries[key] = &entry[V]{value: value}
	return value, nil
}

func (c *Cache[K, V]) Changes(key K) int {
	if e, ok := c.entries[key]; ok {
		return e.changes
	}
	return 0
}

func (c *Cache[K, V]) Update(key K, change func(V) V) (V, error) {
	e, ok := c.entries[key]
	if !ok {
		value, err := c.load(key)
		if err != nil {
			return value, err
		}
		e = &entry[V]{value: change(value), changes: 1}
		c.entries[key] = e
		return e.value, nil
	}
	e.value = change(e.value)
	e.changes++
	return e.value, nil
}
