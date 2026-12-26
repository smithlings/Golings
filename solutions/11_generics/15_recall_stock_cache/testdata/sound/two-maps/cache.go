// Sound: one map for the values and one for the counts, so there is no copy of an entry to write back.

package stockcache

type Cache[K comparable, V any] struct {
	load    func(K) (V, error)
	values  map[K]V
	changes map[K]int
}

func New[K comparable, V any](load func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{load, map[K]V{}, map[K]int{}}
}

func (c *Cache[K, V]) Get(key K) (V, error) {
	if v, ok := c.values[key]; ok {
		return v, nil
	}
	v, err := c.load(key)
	if err == nil {
		c.values[key] = v
	}
	return v, err
}

func (c *Cache[K, V]) Changes(key K) int { return c.changes[key] }

func (c *Cache[K, V]) Update(key K, change func(V) V) (V, error) {
	v, err := c.Get(key)
	if err != nil {
		return v, err
	}
	c.values[key] = change(v)
	c.changes[key]++
	return c.values[key], nil
}
