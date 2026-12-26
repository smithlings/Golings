// Wrong: each price comes from a whole version, but not from the same one.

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
	t.Update(p)
	return t
}

func (t *Tariff) Update(p Prices) {
	t.prices.Store(&p)
}

func (t *Tariff) Fee(gate Gate) int64 {
	fee := t.prices.Load().Hour * gate.Hours()
	return min(fee, t.prices.Load().Day)
}
