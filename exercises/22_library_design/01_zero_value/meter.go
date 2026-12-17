// I AM NOT DONE

// Callers of a library write `var m Meter` or put a Meter inside their own
// struct far more often than they remember to call a constructor. A type
// whose zero value works needs no constructor at all: sync.Mutex,
// bytes.Buffer and strings.Builder all work that way. For that, the zero
// value of every field has to be a valid state, and that includes a nil
// map, which you can read from but not write to.
//
// Ask yourself: Which field would break a zero Meter if it were a nil map?
//
// Done when: a Meter declared with `var m Meter`, or left zero inside
// another struct, starts at a Count of 0 and counts what Add records, and
// meter.go has no NewMeter.
package zerovalue

// Meter counts requests per route.
type Meter struct {
	counts map[string]int
}

// NewMeter returns a ready Meter.
func NewMeter() *Meter {
	return &Meter{counts: make(map[string]int)}
}

// Add counts one request to route.
func (m *Meter) Add(route string) {
	m.counts[route]++
}

// Count reports how many requests route has had.
func (m *Meter) Count(route string) int {
	return m.counts[route]
}
