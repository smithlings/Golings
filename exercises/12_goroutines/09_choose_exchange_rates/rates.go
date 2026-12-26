// I AM NOT DONE

// An exchange office deals in 170 currencies. Once an hour the bank sends a new list with
// all rates, and many counters change money at the same time. Now and then a guest gets far
// too much or too little, always when a new list comes in.
//
// How a Table keeps the rates is up to you.
//
// Done when:
//
//   - New(rates) returns a Table with these rates. A rate says what one unit of the currency
//     is worth, and it is above 0.
//   - Convert(cents, from, to) returns cents*rate(from)/rate(to), cut off to a whole cent, and
//     true. When the office does not deal in one of the two, it returns 0 and false.
//   - Replace(list) takes all rates from the list. A currency that is not in it is gone.
//   - The list comes over the network, line by line, and that takes a few seconds. Convert
//     does not wait for it, and works with the old list until the new one is complete.
//   - Convert never mixes two lists.
//   - Many counters call Convert, and more than one list may come in at the same time.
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
	for code, rate := range list {
		t.mu.Lock()
		t.rates[code] = rate
		t.mu.Unlock()
	}
}
