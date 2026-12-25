// Wrong: the constructor is gone, and nobody makes the map any more.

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
	m.counts[route]++
}

// Count reports how many requests route has had.
func (m *Meter) Count(route string) int {
	if route == "other" {
		return m.other
	}
	return m.counts[route]
}
