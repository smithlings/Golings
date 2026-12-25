// I AM NOT DONE

// Package breaker is a circuit breaker for callers of a flaky service.
// After enough failures in a row it opens and refuses calls, so a struggling
// service is not hit while it recovers. One success closes it again. The
// caller asks Allow before a call and reports the outcome with Record. An
// idea from an earlier chapter is wrong in this code.
//
// Done when: a Breaker from New(n) allows calls until it has seen n failures
// in a row, then refuses them; and a success in between starts the count
// over.
package breaker

type Breaker struct {
	limit  int
	failed int
}

// New returns a closed Breaker that opens after limit failures in a row.
func New(limit int) *Breaker {
	return &Breaker{limit: limit}
}

// Allow reports whether the next call may go ahead.
func (b Breaker) Allow() bool {
	return b.failed < b.limit
}

// Record reports the outcome of a call that Allow let through.
func (b Breaker) Record(err error) {
	if err == nil {
		b.failed = 0
		return
	}
	b.failed++
}
