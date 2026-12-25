// Sound: asks the gate first, and then a plain Mutex is held for a moment only.

package reloadsettings

import (
	"sync"
)

// Prices are in cents.
type Prices struct {
	Hour int64
	Day  int64 // nobody pays more than this for one day
}

// Gate knows how long the car that stands in front of it was here.
type Gate interface{ Hours() int64 }

type Tariff struct {
	mu  sync.Mutex
	now Prices
}

func New(p Prices) *Tariff { return &Tariff{now: p} }

func (t *Tariff) Update(p Prices) {
	t.mu.Lock()
	t.now = p
	t.mu.Unlock()
}

func (t *Tariff) Fee(gate Gate) int64 {
	h := gate.Hours()
	t.mu.Lock()
	defer t.mu.Unlock()
	return min(t.now.Hour*h, t.now.Day)
}
