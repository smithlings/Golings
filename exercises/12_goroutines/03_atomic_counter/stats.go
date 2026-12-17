// I AM NOT DONE

// For a single number shared between goroutines, a mutex is more than you
// need. The sync/atomic package has types whose methods are safe to call
// concurrently: atomic.Int64, atomic.Int32, atomic.Bool, atomic.Pointer[T].
//
//	type Server struct {
//		draining atomic.Bool // zero value is ready to use
//	}
//
//	s.draining.Store(true)
//	if s.draining.Load() { ... }
//
// The integer types also have Add, which changes the number and returns
// the new value in one step.
//
// Prefer these types to the older functions such as atomic.AddInt64(&n, 1).
// With the type, every access goes through a method, so nobody can read the
// field directly by mistake.
//
// Ask yourself: What does an atomic operation guarantee that a read followed by
// a write does not?
//
// Done when: Stats counts every Record call made from many goroutines at once:
// Requests and Failures return exact totals, and go test -race reports no
// race.
package atomiccounter

// Stats is updated by every request handler concurrently.
type Stats struct {
	requests int64
	failures int64
}

func (s *Stats) Record(failed bool) {
	s.requests++
	if failed {
		s.failures++
	}
}

func (s *Stats) Requests() int64 { return s.requests }
func (s *Stats) Failures() int64 { return s.failures }
