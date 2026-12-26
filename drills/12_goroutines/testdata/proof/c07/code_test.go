package c07

import (
	"sync"
	"testing"
)

// downloads runs one order per name. Every download waits until all orders
// have started theirs, so all of them have looked at the map before.
func downloads(names ...string) map[string]int {
	c := NewCache()
	var mu sync.Mutex
	count := map[string]int{}
	var all, orders sync.WaitGroup
	all.Add(len(names))
	for _, name := range names {
		orders.Go(func() {
			c.Get(name, func(name string) []byte {
				all.Done()
				all.Wait()
				mu.Lock()
				defer mu.Unlock()
				count[name]++
				return []byte(name)
			})
		})
	}
	orders.Wait()
	for _, name := range names {
		c.Get(name, func(name string) []byte { count[name]++; return nil })
	}
	return count
}

func TestEachPictureInOneOrder(t *testing.T) {
	if got := downloads("harbour", "church"); got["harbour"] != 1 || got["church"] != 1 {
		t.Errorf("got %v, want one download each", got)
	}
}

func TestTheSamePictureInTwoOrders(t *testing.T) {
	if got := downloads("harbour", "harbour"); got["harbour"] != 2 {
		t.Errorf("got %v, want two downloads of the harbour", got)
	}
}
