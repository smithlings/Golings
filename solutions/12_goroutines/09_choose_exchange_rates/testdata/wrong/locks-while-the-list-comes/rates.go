// Wrong: the lists are not mixed, and every counter waits for the network.

package exchangerates

import (
	"iter"
	"maps"
	"sync"
)

// Table has the rates of today.
type Table struct {
	mu    sync.RWMutex
	rates map[string]int64
}

func New(rates map[string]int64) *Table {
	return &Table{rates: maps.Clone(rates)}
}

// Convert returns what cents of one currency are worth in the other.
func (t *Table) Convert(cents int64, from, to string) (int64, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	have, want := t.rates[from], t.rates[to]
	if have == 0 || want == 0 {
		return 0, false
	}
	return cents * have / want, true
}

// Replace takes the rates from the list of the bank.
func (t *Table) Replace(list iter.Seq2[string, int64]) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rates := maps.Collect(list)
	t.rates = rates
}
