// Wrong: what is recorded between the Load and the Store is lost, and -race is silent.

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

// Take returns the counts since the last Take and starts again from 0.
func (s *Stats) Take() (requests, failures int64) {
	requests, failures = s.requests.Load(), s.failures.Load()
	s.requests.Store(0)
	s.failures.Store(0)
	return requests, failures
}
