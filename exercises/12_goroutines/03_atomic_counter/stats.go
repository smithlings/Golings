// I AM NOT DONE

// For a single number shared between goroutines, a mutex is more than you
// need. The sync/atomic package has types whose methods read and update a
// single value safely from many goroutines. Prefer those types to the older
// functions of the package: with a type, every access goes through a
// method, so nobody can read the field directly by mistake.
//
// Each method is one step, and nothing comes between. Two methods in a row
// are two steps, and any other goroutine may run between them. The race
// detector says nothing about that: it finds unprotected access, not a number
// that is wrong.
//
// Take is called once a minute, while requests keep coming in, and sends the
// counts to a dashboard. Somebody adds up a day of them and compares the sum
// with the access log.
//
// Ask yourself: What happens to a Record that runs in the middle of Take?
//
// Done when:
//
//   - Record may be called on a Stats from many goroutines at once, together
//     with Take, and go test -race reports no race.
//   - Take returns the requests and failures since the last Take, and starts
//     both again from 0.
//   - The results of all Take calls add up to exactly what was recorded. A
//     request and its failure may land in two different Takes.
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

// Take returns the counts since the last Take and starts again from 0.
func (s *Stats) Take() (requests, failures int64) {
	requests, failures = s.requests, s.failures
	s.requests, s.failures = 0, 0
	return requests, failures
}
