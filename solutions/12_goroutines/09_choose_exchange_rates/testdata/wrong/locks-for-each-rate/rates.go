// Wrong: Replace swaps the whole map, and Convert lets go of the lock between its two rates.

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

func (t *Table) rate(code string) int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.rates[code]
}

// Convert returns what cents of one currency are worth in the other.
func (t *Table) Convert(cents int64, from, to string) (int64, bool) {
	have, want := t.rate(from), t.rate(to)
	if have == 0 || want == 0 {
		return 0, false
	}
	return cents * have / want, true
}

// Replace takes the rates from the list of the bank.
func (t *Table) Replace(list iter.Seq2[string, int64]) {
	rates := maps.Collect(list)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rates = rates
}
