package c02

import (
	"sync"
	"testing"
)

func TestLabelsAreOverwritten(t *testing.T) {
	var arrived sync.WaitGroup
	arrived.Add(2)
	var mu sync.Mutex
	seen := map[string]int{}
	PrintLabels([]string{"a.jpg", "b.jpg"}, func(label []byte) {
		arrived.Done()
		arrived.Wait() // both labels are built
		mu.Lock()
		seen[string(label)]++
		mu.Unlock()
	})
	if len(seen) != 1 {
		t.Errorf("labels %v, want the same one twice", seen)
	}
}
