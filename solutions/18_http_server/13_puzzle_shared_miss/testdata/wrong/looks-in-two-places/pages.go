// Wrong: a visitor looks at the kept pages, the fetch ends, then he looks at the running fetches: a second fetch.

package timetable

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// Fetch gets a page from the head office.
type Fetch func(ctx context.Context, path string) (string, error)

// Cache keeps the pages that were fetched.
type Cache struct {
	fetch Fetch
	mu    sync.Mutex   // for calls
	mk    sync.RWMutex // for kept
	kept  map[string]string
	calls map[string]*call
}

type call struct {
	done chan struct{}
	body string
	err  error
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch, kept: map[string]string{}, calls: map[string]*call{}}
}

// Get returns the page for path.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	c.mk.RLock()
	body, ok := c.kept[path]
	c.mk.RUnlock()
	if ok {
		return body, nil
	}
	c.mu.Lock()
	p := c.calls[path]
	if p == nil {
		p = &call{done: make(chan struct{})}
		c.calls[path] = p
		go c.load(context.WithoutCancel(ctx), path, p)
	}
	c.mu.Unlock()
	select {
	case <-p.done:
		return p.body, p.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (c *Cache) load(ctx context.Context, path string, p *call) {
	defer func() {
		if r := recover(); r != nil {
			p.err = fmt.Errorf("fetch %s: panic: %v", path, r)
		}
		if p.err == nil {
			c.mk.Lock()
			c.kept[path] = p.body
			c.mk.Unlock()
		}
		c.mu.Lock()
		delete(c.calls, path)
		c.mu.Unlock()
		close(p.done)
	}()
	p.body, p.err = c.fetch(ctx, path)
}

// ServeHTTP answers with the page for the path of the request.
func (c *Cache) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := c.Get(r.Context(), r.URL.Path)
	if err != nil {
		http.Error(w, "the timetable is not available", http.StatusBadGateway)
		return
	}
	io.WriteString(w, body)
}
