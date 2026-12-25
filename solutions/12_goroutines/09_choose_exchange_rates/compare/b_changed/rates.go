package exchangerates

import (
	"iter"
	"maps"
	"sync"
	"sync/atomic"
)

// Table has the rates of today. Nobody changes a map after it was stored here.
type Table struct {
	change sync.Mutex // held from Load to Store, so that no change gets lost
	rates  atomic.Pointer[map[string]int64]
}

func New(rates map[string]int64) *Table {
	t := &Table{}
	t.Replace(maps.All(rates))
	return t
}

// Convert returns what cents of one currency are worth in the other.
func (t *Table) Convert(cents int64, from, to string) (int64, bool) {
	rates := *t.rates.Load()
	have, want := rates[from], rates[to]
	if have == 0 || want == 0 {
		return 0, false
	}
	return cents * have / want, true
}

// Replace takes the rates from the list of the bank.
func (t *Table) Replace(list iter.Seq2[string, int64]) {
	rates := maps.Collect(list)
	t.change.Lock()
	defer t.change.Unlock()
	t.rates.Store(&rates)
}

// Set changes one rate, or adds it.
func (t *Table) Set(code string, rate int64) {
	t.change.Lock()
	defer t.change.Unlock()
	rates := maps.Clone(*t.rates.Load())
	rates[code] = rate
	t.rates.Store(&rates)
}

// All gives all rates of one moment.
func (t *Table) All() iter.Seq2[string, int64] {
	return maps.All(*t.rates.Load())
}
