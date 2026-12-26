// When two goroutines touch the same variable and at least one writes, that
// is a data race. It is a bug even when the result looks right: a reader may
// get an old value, or half of a new one, and a map written concurrently can
// crash the program. `go test -race`, which golings uses, detects the races
// that happen during the test, and fails it.
//
// counts[path]++ is three steps: read, add 1, write. When two goroutines both read
// 7, both write 8, and one hit is lost.
//
// A mutex lets one goroutine at a time into a critical section. It only
// protects data that every reader and every writer goes through it for:
//
//	var mu sync.Mutex
//	mu.Lock()   // waits until nobody else holds the lock
//	mu.Unlock() // lets the next one in
//
// Ask yourself: Which reads would race if they skipped the lock, and why is the
// lock next to the data?
//
// Done when: Views from NewViews counts every Hit, even when many goroutines
// call Hit at once, Count reports each path's exact total, and go test -race
// reports no race.
package mutex

import "sync"

// Views counts page views per path. Handlers call Hit concurrently.
type Views struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewViews() *Views {
	return &Views{counts: make(map[string]int)}
}

func (v *Views) Hit(path string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.counts[path]++
}

func (v *Views) Count(path string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.counts[path]
}
