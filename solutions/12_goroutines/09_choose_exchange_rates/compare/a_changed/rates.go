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
	rates := maps.Collect(list)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rates = rates
}

// Set changes one rate, or adds it.
func (t *Table) Set(code string, rate int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rates[code] = rate
}

// All gives all rates of one moment. The loop may take its time, so it gets a copy.
func (t *Table) All() iter.Seq2[string, int64] {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return maps.All(maps.Clone(t.rates))
}
