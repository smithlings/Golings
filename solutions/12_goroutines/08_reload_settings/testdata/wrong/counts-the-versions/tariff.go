// Wrong: a number for each version keeps readers safe from one office. With two at once their prices mix.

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

type Tariff struct{ v, hour, day atomic.Int64 }

func New(p Prices) *Tariff { t := &Tariff{}; t.Update(p); return t }

func (t *Tariff) Update(p Prices) {
	t.v.Add(1)
	t.hour.Store(p.Hour)
	t.day.Store(p.Day)
	t.v.Add(1)
}

func (t *Tariff) Fee(gate Gate) int64 {
	h := gate.Hours()
	for {
		v := t.v.Load()
		a, b := t.hour.Load(), t.day.Load()
		if v%2 == 0 && v == t.v.Load() {
			return min(a*h, b)
		}
	}
}
