// A car park has a price for one hour and a highest price for one day. The office changes
// both at once, while cars are leaving. On the day of the last change one driver paid 30 euros,
// and that is not possible with the old prices and not with the new ones.
//
// The race detector finds nothing. Each number is an atomic one, and each is right. Fill in
// PREDICT.md first.
//
// An atomic.Pointer[T] holds one pointer, which goroutines may read and replace at the same
// time:
//
//	var menu atomic.Pointer[Menu]
//	menu.Store(&Menu{Soup: "tomato"}) // from now on, everybody gets this one
//	today := menu.Load()              // the one that is there at this moment
//
// It protects the pointer, not what it points to. So nobody changes a Menu after Store.
//
// Done when:
//
//   - Fee returns the price per hour times the hours that the Gate reports, but not more
//     than the highest price for a day. Both come from the same Prices, those of New or of
//     one Update, also when an Update happens in the meantime. Either the old or the new
//     ones are fine.
//   - Asking the gate can take a while. An Update does not wait for that.
//   - A Fee that starts after an Update has returned uses the new prices.
//   - Many gates call Fee, and two offices call Update, all at the same time.
//   - Fee makes no allocation.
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
	p := t.prices.Load() // once, so that both prices belong together
	return min(p.Hour*gate.Hours(), p.Day)
}
