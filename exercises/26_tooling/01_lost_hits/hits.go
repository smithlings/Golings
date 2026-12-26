// I AM NOT DONE

// The dashboard shows zero hits for every page, though the handler calls
// Hit on each request. Nothing panics and the code compiles. Some bugs are
// easier to find with a checker that reads the code than by reading it
// yourself. go vet runs a set of such checks over a package (the chapter
// README has the command). Each report is one line:
//
//	file.go:LINE:COL: what the check found
//
// An empty report and exit status 0 mean no check found anything. To learn
// what a check looks for, `go tool vet help` lists them by name.
//
// Done when: Count on a Hits reports every Hit, including ones made from
// several goroutines at once, and go vet reports nothing for this package.
package losthits

import "sync"

// Hits counts requests per path. The zero value is ready to use.
type Hits struct {
	mu     sync.Mutex
	counts map[string]int
}

// Hit records one request for path.
func (h Hits) Hit(path string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[path]++
}

// Count returns the number of requests recorded for path.
func (h *Hits) Count(path string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.counts[path]
}
