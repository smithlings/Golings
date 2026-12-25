// Wrong: takes an empty list for a mistake of the bank and keeps the old rates.

package exchangerates

import (
	"iter"
	"maps"
	"sync"
)

type Table struct {
	mu    sync.RWMutex
	rates map[string]int64
}

func New(rates map[string]int64) *Table { return &Table{rates: maps.Clone(rates)} }

func (t *Table) Convert(cents int64, from, to string) (int64, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	have, want := t.rates[from], t.rates[to]
	if have == 0 || want == 0 {
		return 0, false
	}
	return cents * have / want, true
}

func (t *Table) Replace(list iter.Seq2[string, int64]) {
	next := maps.Collect(list)
	if len(next) == 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rates = next
}
