// For a single number shared between goroutines, a mutex is more than you
// need. The sync/atomic package has types whose methods read and update a
// single value safely from many goroutines. Prefer those types to the older
// functions of the package: with a type, every access goes through a
// method, so nobody can read the field directly by mistake.
//
// Ask yourself: What does an atomic operation guarantee that a read followed by
// a write does not?
//
// Done when: Stats counts every Record call made from many goroutines at once:
// Requests and Failures return exact totals, and go test -race reports no
// race.
package atomiccounter

import "sync/atomic"

// Stats is updated by every request handler concurrently.
type Stats struct {
	requests atomic.Int64
	failures atomic.Int64
}

func (s *Stats) Record(failed bool) {
	s.requests.Add(1)
	if failed {
		s.failures.Add(1)
	}
}

func (s *Stats) Requests() int64 { return s.requests.Load() }
func (s *Stats) Failures() int64 { return s.failures.Load() }
