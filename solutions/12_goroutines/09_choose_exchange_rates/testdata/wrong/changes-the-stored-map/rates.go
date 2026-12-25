// Wrong: the pointer is safe, and the map behind it is changed while others read it.

package exchangerates

import (
	"iter"
	"maps"
	"sync/atomic"
)

// Table has the rates of today. Nobody changes a map after it was stored here.
type Table struct {
	rates atomic.Pointer[map[string]int64]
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
	if t.rates.Load() == nil {
		t.rates.Store(&map[string]int64{})
	}
	rates := *t.rates.Load()
	clear(rates)
	maps.Insert(rates, list)
}
