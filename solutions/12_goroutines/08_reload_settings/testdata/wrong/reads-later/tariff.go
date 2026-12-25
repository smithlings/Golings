// Wrong: still two numbers, and an Update fits between the two reads.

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

// Tariff has the prices of today. Many gates use it at the same time.
type Tariff struct {
	hour atomic.Int64
	day  atomic.Int64
}

func New(p Prices) *Tariff {
	t := &Tariff{}
	t.Update(p)
	return t
}

func (t *Tariff) Update(p Prices) {
	t.hour.Store(p.Hour)
	t.day.Store(p.Day)
}

func (t *Tariff) Fee(gate Gate) int64 {
	h := gate.Hours()
	return min(t.hour.Load()*h, t.day.Load())
}
