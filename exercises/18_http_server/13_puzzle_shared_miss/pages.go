// I AM NOT DONE

// A hundred visitors want the same missing page. Fetch it once, and let nobody
// suffer when one of them leaves.
//
// The website of a ferry company shows timetables. Its head office makes each
// page, and that takes three seconds. When the company sends out a mail, a
// hundred people click on the same new timetable at once. The code below then
// asks the head office a hundred times.
//
// Several solutions are good. Fill in PREDICT.md first. The tests come in the
// order in which the parts are usually solved, so look at the first one that
// fails.
//
// Done when: Get, on a Cache from New(fetch), returns the page for a path, and
//   - a page that was fetched is kept. It does not change, so fetch is never
//     asked for it again. That also holds for a page without text.
//   - visitors who want a page that is just being fetched get the result of that
//     fetch.
//   - nobody waits for the fetch of another page.
//   - a visitor whose ctx ends gets the error of ctx at once. The others still
//     get their page, whoever it was that left.
//   - a visitor gets the page also when all the others before him have left.
//   - when fetch fails, all who waited get its error. It is not kept: the next
//     visitor asks again.
//   - when fetch panics, all who waited get an error, and the server goes on, also
//     if nobody waits any more.
//   - a Cache that is fetching nothing has no goroutine. So none of them can own the
//     map: the tests cannot work with one that stays.
//
// You need one new tool. recover ends a panic and returns what was passed to it, and nil
// if there was none. It works only in a deferred function, in the goroutine that panicked:
//
//	defer func() {
//		if r := recover(); r != nil { /* turn r into an error */ }
//	}()
//
// You may let a fetch go on after everybody has left, or stop it. fetch gives up
// by itself after ten seconds.
package timetable

import (
	"context"
	"io"
	"net/http"
)

// Fetch gets a page from the head office.
type Fetch func(ctx context.Context, path string) (string, error)

// Cache keeps the pages that were fetched.
type Cache struct {
	fetch Fetch
}

// New returns an empty Cache.
func New(fetch Fetch) *Cache {
	return &Cache{fetch: fetch}
}

// Get returns the page for path. ctx belongs to one visitor and ends when he
// leaves.
func (c *Cache) Get(ctx context.Context, path string) (string, error) {
	return c.fetch(ctx, path)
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
