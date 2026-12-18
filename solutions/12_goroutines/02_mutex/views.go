// When two goroutines touch the same variable and at least one writes, that
// is a data race. The result is undefined, and a map written concurrently
// can crash the program. `go test -race`, which golings uses, detects races
// and fails the test.
//
// A mutex lets one goroutine at a time into a critical section. It only
// protects data that every reader and every writer goes through it for.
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
