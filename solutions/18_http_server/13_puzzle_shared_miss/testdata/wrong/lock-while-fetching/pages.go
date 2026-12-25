// Wrong: everybody waits for the one fetch, also for other pages.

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
	pages map[string]string
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch, pages: map[string]string{}}
}

// Get returns the page for path.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if body, ok := c.pages[path]; ok {
		return body, nil
	}
	body, err := c.fetch(ctx, path)
	if err != nil {
		return "", err
	}
	c.pages[path] = body
	return body, nil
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
