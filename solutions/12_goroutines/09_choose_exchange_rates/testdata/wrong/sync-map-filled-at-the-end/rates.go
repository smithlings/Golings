// Wrong: the rates change one after the other in a sync.Map, so Convert can see a mixture.

package exchangerates

import (
	"iter"
	"maps"
	"sync"
)

type Table struct{ rates *sync.Map }

func New(rates map[string]int64) *Table {
	t := &Table{&sync.Map{}}
	t.Replace(maps.All(rates))
	return t
}

func (t *Table) Convert(cents int64, from, to string) (int64, bool) {
	a, ok1 := t.rates.Load(from)
	b, ok2 := t.rates.Load(to)
	if !ok1 || !ok2 {
		return 0, false
	}
	return cents * a.(int64) / b.(int64), true
}

func (t *Table) Replace(list iter.Seq2[string, int64]) {
	fresh := maps.Collect(list)
	for code, rate := range fresh {
		t.rates.Store(code, rate)
	}
	t.rates.Range(func(k, _ any) bool {
		if _, ok := fresh[k.(string)]; !ok {
			t.rates.Delete(k)
		}
		return true
	})
}
