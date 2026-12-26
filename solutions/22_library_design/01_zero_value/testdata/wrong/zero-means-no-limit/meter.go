// Wrong: a sensible meaning, but not the one in the documentation.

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
	limit := m.MaxRoutes
	if limit == 0 {
		limit = int(^uint(0) >> 1)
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
