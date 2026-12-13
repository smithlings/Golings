// When two goroutines touch the same variable and at least one writes, that
// is a data race. The result is undefined, and a map written concurrently
// can crash the program. `go test -race`, which golings uses, detects races
// and fails the test.
//
// sync.Mutex lets one goroutine at a time into a critical section. Put the
// mutex next to the data it guards, and lock for reads as well as writes:
//
//	type Inventory struct {
//		mu    sync.Mutex
//		stock map[string]int
//	}
//
//	func (i *Inventory) Take(sku string) {
//		i.mu.Lock()
//		defer i.mu.Unlock()
//		i.stock[sku]--
//	}
//
// TODO:
//  1. Run the exercise and read the race report.
//  2. Add a sync.Mutex to Views and lock it in both Hit and Count.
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
