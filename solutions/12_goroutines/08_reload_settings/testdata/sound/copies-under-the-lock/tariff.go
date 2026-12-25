// Sound: copies both prices under a lock, and asks the gate without it.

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
	mu  sync.RWMutex
	now Prices
}

func New(p Prices) *Tariff { return &Tariff{now: p} }

func (t *Tariff) Update(p Prices) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.now = p
}

func (t *Tariff) Fee(gate Gate) int64 {
	t.mu.RLock()
	p := t.now
	t.mu.RUnlock()
	return min(p.Hour*gate.Hours(), p.Day)
}
