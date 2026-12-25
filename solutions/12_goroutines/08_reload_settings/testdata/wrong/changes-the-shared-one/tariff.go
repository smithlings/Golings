// Wrong: the prices behind the pointer change while a gate is using them.

package reloadsettings

import "sync/atomic"

// Prices are in cents.
type Prices struct {
	Hour int64
	Day  int64 // nobody pays more than this for one day
}

// Gate knows how long the car that stands in front of it was here.
type Gate interface{ Hours() int64 }

// Tariff has the prices of today. Many gates use it at the same time.
type Tariff struct {
	prices atomic.Pointer[Prices] // never changed after Store
}

func New(p Prices) *Tariff {
	t := &Tariff{}
	t.prices.Store(&p)
	return t
}

func (t *Tariff) Update(p Prices) {
	shared := t.prices.Load()
	shared.Hour, shared.Day = p.Hour, p.Day
}

func (t *Tariff) Fee(gate Gate) int64 {
	p := t.prices.Load() // once, so that both prices belong together
	return min(p.Hour*gate.Hours(), p.Day)
}
