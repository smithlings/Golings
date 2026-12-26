package ratelimit

import (
	"math"
	"time"
)

// A bucket holds the tokens of one key. It fills at a steady rate up to a
// limit, and every allowed event takes one token out. This is the token
// bucket algorithm, the same one golang.org/x/time/rate uses.
type bucket struct {
	tokens float64
	last   time.Time
}

// newBucket returns a full bucket, so a new key may use its whole burst
// at once.
func newBucket(now time.Time, burst float64) *bucket {
	return &bucket{tokens: burst, last: now}
}

// refill adds the tokens earned since the last refill, up to burst. A
// clock that went backwards adds nothing rather than taking tokens away.
func (b *bucket) refill(now time.Time, rate, burst float64) {
	if elapsed := now.Sub(b.last); elapsed > 0 {
		b.tokens = min(burst, b.tokens+elapsed.Seconds()*rate)
	}
	b.last = now
}

// take uses one token if there is one, and reports whether it did.
func (b *bucket) take() bool {
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// wait returns how long until the bucket holds a whole token again,
// rounded up to a whole second, the unit of the Retry-After header. A
// bucket that never refills waits forever, reported as math.MaxInt64.
func (b *bucket) wait(rate float64) time.Duration {
	if b.tokens >= 1 {
		return 0
	}
	if rate <= 0 {
		return math.MaxInt64
	}
	secs := math.Ceil((1 - b.tokens) / rate)
	return time.Duration(secs) * time.Second
}

// idle reports whether the bucket is full again by now, so forgetting it
// loses nothing: a new bucket for the same key would start full too.
func (b *bucket) idle(now time.Time, rate, burst float64) bool {
	return b.tokens+now.Sub(b.last).Seconds()*rate >= burst
}
