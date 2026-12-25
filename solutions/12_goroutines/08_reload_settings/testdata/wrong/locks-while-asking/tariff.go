// Wrong: the office waits until the gate has counted the hours.

package reloadsettings

import "sync"

// Prices are in cents.
type Prices struct {
	Hour int64
	Day  int64 // nobody pays more than this for one day
}

// Gate knows how long the car that stands in front of it was here.
type Gate interface{ Hours() int64 }

// Tariff has the prices of today. Many gates use it at the same time.
type Tariff struct {
	mu     sync.Mutex
	prices Prices
}

func New(p Prices) *Tariff {
	t := &Tariff{}
	t.Update(p)
	return t
}

func (t *Tariff) Update(p Prices) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prices = p
}

func (t *Tariff) Fee(gate Gate) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return min(t.prices.Hour*gate.Hours(), t.prices.Day)
}
