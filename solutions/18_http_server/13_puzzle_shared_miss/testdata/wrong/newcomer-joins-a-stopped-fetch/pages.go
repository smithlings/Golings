// Wrong: whoever comes after the last one left gets his "context canceled".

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

	mu    sync.Mutex
	pages map[string]*page // also those that are on their way
}

// page is one fetch and its result. body and err may be read once done is closed.
type page struct {
	done chan struct{}
	body string
	err  error

	waiting int // guarded by Cache.mu
	stop    context.CancelFunc
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch, pages: map[string]*page{}}
}

// Get returns the page for path.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	c.mu.Lock()
	p := c.pages[path]
	if p == nil {
		p = &page{done: make(chan struct{})}
		c.pages[path] = p
		var fetchCtx context.Context
		fetchCtx, p.stop = context.WithCancel(context.WithoutCancel(ctx))
		go c.load(fetchCtx, path, p)
	}
	p.waiting++
	c.mu.Unlock()

	select {
	case <-p.done:
		return p.body, p.err
	case <-ctx.Done():
		c.mu.Lock()
		defer c.mu.Unlock()
		if p.waiting--; p.waiting == 0 {
			p.stop()
		}
		return "", ctx.Err()
	}
}

// load fills p. A page that failed is forgotten before anybody hears of it.
func (c *Cache) load(ctx context.Context, path string, p *page) {
	defer close(p.done)
	defer func() {
		if r := recover(); r != nil {
			p.err = fmt.Errorf("fetch %s: panic: %v", path, r)
		}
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
