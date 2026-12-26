package c01

import (
	"strconv"
	"sync"
	"testing"
)

// update sends n bikes in batches of 20 and counts how often each was sent.
// No goroutine gets its turn before all of them have started, and the last
// one starts after the last change of batch.
func update(n int) map[string]int {
	bikes := make([]string, n)
	for i := range bikes {
		bikes[i] = strconv.Itoa(i)
	}
	var started sync.WaitGroup
	started.Add((n + 19) / 20)
	waitTurn := func() {
		started.Done()
		started.Wait()
	}
	var mu sync.Mutex
	sent := map[string]int{}
	UpdateLocks(bikes, waitTurn, func(batch []string) {
		mu.Lock()
		defer mu.Unlock()
		for _, bike := range batch {
			sent[bike]++
		}
	})
	return sent
}

func TestOneBatchIsRight(t *testing.T) {
	if sent := update(20); len(sent) != 20 || sent["0"] != 1 {
		t.Errorf("%d of 20 bikes, the first one %d times", len(sent), sent["0"])
	}
}

func TestOnlyTheLastBatchIsSent(t *testing.T) {
	sent := update(100)
	if len(sent) != 20 || sent["80"] != 5 || sent["0"] != 0 {
		t.Errorf("%d bikes, number 80 %d times and number 0 %d times, want 20, 5 and 0", len(sent), sent["80"], sent["0"])
	}
}
