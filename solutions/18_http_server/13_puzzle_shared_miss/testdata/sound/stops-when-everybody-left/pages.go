// Sound: counts who waits and stops the fetch when the last one has gone. It saves work for the head office and needs more care: a newcomer must not join a fetch that was just stopped.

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
	kept  map[string]string
	calls map[string]*call
}

type call struct {
	waiting int
	stop    context.CancelFunc
	done    chan struct{}
	body    string
	err     error
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch, kept: map[string]string{}, calls: map[string]*call{}}
}

// Get returns the page for path.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	c.mu.Lock()
	if body, ok := c.kept[path]; ok {
		c.mu.Unlock()
		return body, nil
	}
	p := c.calls[path]
	if p == nil {
		own, stop := context.WithCancel(context.WithoutCancel(ctx))
		p = &call{stop: stop, done: make(chan struct{})}
		c.calls[path] = p
		go c.load(own, path, p)
	}
	p.waiting++
	c.mu.Unlock()
	select {
	case <-p.done:
		return p.body, p.err
	case <-ctx.Done():
		c.mu.Lock()
		if p.waiting--; p.waiting == 0 {
			p.stop()
			if c.calls[path] == p {
				delete(c.calls, path)
			}
		}
		c.mu.Unlock()
		return "", ctx.Err()
	}
}

func (c *Cache) load(ctx context.Context, path string, p *call) {
	defer func() {
		if r := recover(); r != nil {
			p.err = fmt.Errorf("fetch %s: panic: %v", path, r)
		}
		p.stop()
		c.mu.Lock()
		if p.err == nil {
			c.kept[path] = p.body
		}
		if c.calls[path] == p {
			delete(c.calls, path)
		}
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
