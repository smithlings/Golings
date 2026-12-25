// Callers of a library write `var m Meter` or put a Meter inside their own
// struct far more often than they remember to call a constructor. A type
// whose zero value works needs no constructor at all: sync.Mutex,
// bytes.Buffer and strings.Builder all work that way. For that, the zero
// value of every field has to be a valid state, and that includes a nil
// map, which you can read from but not write to.
//
// The other fields need a meaning for zero too. In http.Server, a ReadTimeout
// of 0 means "no timeout". Write what zero means next to the field: a caller
// who leaves the field out never sees your code.
//
// Ask yourself: Everything that NewMeter does today has to happen somewhere else.
// Where?
//
// Done when:
//
//   - A Meter declared with `var m Meter`, or left zero inside another struct,
//     starts at a Count of 0 and counts what Add records.
//   - MaxRoutes limits how many different routes a Meter keeps. A caller may set
//     it in a literal, and 0 means 100.
//   - When a Meter is full, a new route counts under "other", which takes no
//     place of its own. Routes that it already has go on counting.
//   - A caller may also call Add("other"). That counts under "other" too, full or
//     not.
//   - meter.go has no NewMeter.
package zerovalue

// Meter counts requests per route. The zero value is ready to use.
type Meter struct {
	// MaxRoutes is how many different routes the Meter keeps, 100 if it is 0.
	// The requests to all further routes are counted together, as "other".
	MaxRoutes int

	counts map[string]int
	other  int // requests to routes that found no place
}

// Add counts one request to route.
func (m *Meter) Add(route string) {
	if route == "other" {
		m.other++
		return
	}
	limit := m.MaxRoutes
	if limit == 0 {
		limit = 100
	}
	if _, known := m.counts[route]; !known && len(m.counts) >= limit {
		m.other++
		return
	}
	if m.counts == nil {
		m.counts = make(map[string]int)
	}
	m.counts[route]++
}

// Count reports how many requests route has had.
func (m *Meter) Count(route string) int {
	if route == "other" {
		return m.other
	}
	return m.counts[route]
}
