// For a single number shared between goroutines, a mutex is more than you
// need. The sync/atomic package has types whose methods are safe to call
// concurrently: atomic.Int64, atomic.Int32, atomic.Bool, atomic.Pointer[T].
//
//	type Pool struct {
//		open atomic.Int32 // zero value is ready to use
//	}
//
//	p.open.Add(1)
//	n := p.open.Load()
//
// Prefer these types to the older functions such as atomic.AddInt64(&n, 1).
// With the type, every access goes through a method, so nobody can read the
// field directly by mistake.
//
// TODO:
//  1. Run the exercise and read the race report.
//  2. Change both fields to atomic types and use their methods.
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
