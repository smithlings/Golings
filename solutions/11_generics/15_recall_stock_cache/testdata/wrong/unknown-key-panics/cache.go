// Wrong: Changes panics for a key that nobody has asked for.

package stockcache

type entry[V any] struct {
	value   V
	changes int
}

type Cache[K comparable, V any] struct {
	load    func(K) (V, error)
	entries map[K]*entry[V]
}

func New[K comparable, V any](load func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{load, map[K]*entry[V]{}}
}

func (c *Cache[K, V]) entry(key K) (*entry[V], error) {
	if e, ok := c.entries[key]; ok {
		return e, nil
	}
	value, err := c.load(key)
	if err != nil {
		return nil, err
	}
	e := &entry[V]{value: value}
	c.entries[key] = e
	return e, nil
}

func (c *Cache[K, V]) Get(key K) (V, error) {
	e, err := c.entry(key)
	if err != nil {
		return *new(V), err
	}
	return e.value, nil
}

func (c *Cache[K, V]) Changes(key K) int {
	return c.entries[key].changes
}

func (c *Cache[K, V]) Update(key K, change func(V) V) (V, error) {
	e, err := c.entry(key)
	if err != nil {
		return *new(V), err
	}
	e.value = change(e.value)
	e.changes++
	return e.value, nil
}
