// Wrong: a panic in the fetch is outside of net/http, and nobody catches it.

package timetable

import (
	"context"
	"io"
	"net/http"
	"sync"
)

// Fetch gets a page from the head office.
type Fetch func(ctx context.Context, path string) (string, error)

// Cache keeps the pages that were fetched.
type Cache struct {
	fetch Fetch

	mu    sync.Mutex
	pages map[string]*page // also those that are on their way
}

// page is one fetch and its result. body and err may be read once done is closed.
type page struct {
	done chan struct{}
	body string
	err  error
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch, pages: map[string]*page{}}
}

// Get returns the page for path. ctx belongs to one visitor and ends when he
// leaves.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	c.mu.Lock()
	p := c.pages[path]
	if p == nil {
		p = &page{done: make(chan struct{})}
		c.pages[path] = p
		// The fetch belongs to everybody who waits, not to this visitor.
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

// load fills p. A page that failed is forgotten before anybody hears of it.
func (c *Cache) load(ctx context.Context, path string, p *page) {
	defer close(p.done)
	defer func() {
		if p.err != nil {
			c.mu.Lock()
			delete(c.pages, path)
			c.mu.Unlock()
		}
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
