package c07

import "sync"

type Cache struct {
	mu   sync.Mutex
	pics map[string][]byte
}

func (c *Cache) Get(name string, download func(string) []byte) []byte {
	c.mu.Lock()
	pic, ok := c.pics[name]
	c.mu.Unlock()
	if ok {
		return pic
	}
	pic = download(name)
	c.mu.Lock()
	c.pics[name] = pic
	c.mu.Unlock()
	return pic
}

func NewCache() *Cache { return &Cache{pics: map[string][]byte{}} }
