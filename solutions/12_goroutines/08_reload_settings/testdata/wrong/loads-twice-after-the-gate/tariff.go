// Wrong: the gap is only shorter, and an Update still fits into it.

package reloadsettings

import (
	"sync/atomic"
)

// Prices are in cents.
type Prices struct {
	Hour int64
	Day  int64 // nobody pays more than this for one day
}

// Gate knows how long the car that stands in front of it was here.
type Gate interface{ Hours() int64 }

type Tariff struct{ now atomic.Pointer[Prices] }

func New(p Prices) *Tariff {
	t := &Tariff{}
	t.now.Store(&p)
	return t
}

func (t *Tariff) Update(p Prices) { t.now.Store(&p) }

func (t *Tariff) Fee(gate Gate) int64 {
	h := gate.Hours()
	return min(t.now.Load().Hour*h, t.now.Load().Day)
}
