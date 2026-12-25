// The tills of a shop ask the store room how many of each article are left. The store room is
// slow to answer, so a till asks once for each article and keeps count from then on.
//
// The shop had 12 umbrellas. "The till showed 11 after the first one was sold, and 10
// after the second. That was right. It still showed 10 when the last one was gone."
//
// Something learned in an earlier chapter is wrong in this code.
//
// Done when:
//
//   - New(load) returns an empty Cache. Get returns the value of a key. The first time it comes from load, and later from the Cache.
//   - Update calls change with the value that Get would return, keeps the result, and returns it.
//   - load is called once for each key. When it fails, Get and Update return its error, change is
//     not called, and the next call asks load again.
//   - Changes says how often a key was updated: 0 for one that nobody has asked for. An Update
//     that returns an error does not count.
package stockcache

// entry is what a Cache keeps for one key.
type entry[V any] struct {
	value   V
	changes int
}

// Cache keeps values that are slow to load. K is the article, and V is what we know about it.
type Cache[K comparable, V any] struct {
	load    func(K) (V, error)
	entries map[K]entry[V]
}

func New[K comparable, V any](load func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{load: load, entries: map[K]entry[V]{}}
}

func (c *Cache[K, V]) Get(key K) (V, error) {
	if e, ok := c.entries[key]; ok {
		return e.value, nil
	}
	value, err := c.load(key)
	if err != nil {
		return value, err
	}
	c.entries[key] = entry[V]{value: value}
	return value, nil
}

func (c *Cache[K, V]) Changes(key K) int {
	return c.entries[key].changes
}

func (c *Cache[K, V]) Update(key K, change func(V) V) (V, error) {
	e, ok := c.entries[key]
	if !ok {
		value, err := c.load(key)
		if err != nil {
			return value, err
		}
		e = entry[V]{value: change(value), changes: 1}
		c.entries[key] = e
		return e.value, nil
	}
	e.value = change(e.value)
	e.changes++
	c.entries[key] = e
	return e.value, nil
}
