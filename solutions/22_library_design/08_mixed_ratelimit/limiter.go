package ratelimit

import (
	"cmp"
	"errors"
	"fmt"
	"sync"
	"time"
)

// DefaultRate is the rate a Limiter with zero Rate uses.
const DefaultRate = 10

// ErrLimited means the key has used up its tokens for now.
var ErrLimited = errors.New("rate limited")

// Limiter allows Rate events per second per key, in bursts of up to Burst.
// The zero value allows DefaultRate per second. A Limiter is safe for
// concurrent use and must not be copied after first use.
type Limiter struct {
	Rate  int // events per second; 0 means DefaultRate
	Burst int // most events at once; 0 means Rate

	mu      sync.Mutex
	buckets map[string]*bucket
}

// limits returns the rate and burst to use, with the defaults applied.
func (l *Limiter) limits() (rate, burst float64) {
	r := cmp.Or(l.Rate, DefaultRate)
	b := cmp.Or(l.Burst, r)
	return float64(r), float64(b)
}

// bucketFor returns the bucket of key, refilled up to now, creating it if
// key is new. The caller must hold l.mu.
func (l *Limiter) bucketFor(key string, now time.Time) *bucket {
	rate, burst := l.limits()
	if l.buckets == nil {
		l.buckets = make(map[string]*bucket)
	}
	b, ok := l.buckets[key]
	if !ok {
		b = newBucket(now, burst)
		l.buckets[key] = b
	}
	b.refill(now, rate, burst)
	return b
}

// Take uses one token of key. It returns an error matching ErrLimited
// when key has none left.
func (l *Limiter) Take(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.bucketFor(key, time.Now()).take() {
		return fmt.Errorf("key %q: %w", key, ErrLimited)
	}
	return nil
}

// retryAfter returns how long key must wait for its next token.
func (l *Limiter) retryAfter(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	rate, _ := l.limits()
	return l.bucketFor(key, time.Now()).wait(rate)
}

// Sweep forgets every key whose bucket has filled up again, and returns
// how many it forgot. A server that sees many clients calls it now and
// then, so the map does not grow without end. Forgetting a full bucket
// changes nothing a client can notice.
func (l *Limiter) Sweep() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	rate, burst := l.limits()
	now := time.Now()
	n := 0
	for key, b := range l.buckets {
		if b.idle(now, rate, burst) {
			delete(l.buckets, key)
			n++
		}
	}
	return n
}
