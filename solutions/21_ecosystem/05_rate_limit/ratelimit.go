// golang.org/x/time/rate is a token-bucket rate limiter. The bucket holds
// up to `burst` tokens and refills at `r` tokens per second. Every action
// takes one. That is how you stay under a partner API's "10 requests per
// second".
//
//	if !limiter.Allow() { // non-blocking: take a token or say no
//		http.Error(w, "slow down", http.StatusTooManyRequests)
//	}
//
// A rate.Limit is events per second. For a single goroutine working at a
// fixed pace, a time.Ticker from the standard library is enough. Use the
// limiter when you need bursts, one limit shared by several goroutines, or
// a wait that gives up when the context ends.
//
// Ask yourself: When would a ticker be enough, and when do you need the
// limiter?
//
// Done when: a Notifier from NewNotifier sends at most perSecond messages a
// second after the first burst, and Notify returns an error, without
// sending more, once ctx's deadline cannot be met.
package ratelimit

import (
	"context"
	"fmt"

	"golang.org/x/time/rate"
)

type Notifier struct {
	limiter *rate.Limiter
	send    func(msg string)
}

func NewNotifier(perSecond float64, burst int, send func(msg string)) *Notifier {
	return &Notifier{
		limiter: rate.NewLimiter(rate.Limit(perSecond), burst),
		send:    send,
	}
}

func (n *Notifier) Notify(ctx context.Context, msgs []string) error {
	for i, msg := range msgs {
		if err := n.limiter.Wait(ctx); err != nil {
			return fmt.Errorf("notify %d of %d: %w", i+1, len(msgs), err)
		}
		n.send(msg)
	}
	return nil
}
