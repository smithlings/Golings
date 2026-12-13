// golang.org/x/time/rate is a token-bucket rate limiter. The bucket holds
// up to `burst` tokens and refills at `r` tokens per second. Every action
// takes one. Wait blocks until a token is free or the context ends, which
// is how you stay under a partner API's "10 requests per second".
//
//	limiter := rate.NewLimiter(rate.Every(200*time.Millisecond), 1) // 5 per second, no bursts
//	if err := limiter.Wait(ctx); err != nil { return err }            // ctx cancelled or deadline too close
//
// Allow() is the non-blocking form, for servers that reject a request
// instead of waiting. For a single goroutine working at a fixed pace, a
// time.Ticker from the standard library is enough. Use the limiter when you
// need bursts, one limit shared by several goroutines, or Wait's context
// handling.
//
// TODO:
//  1. Make NewNotifier build a limiter allowing perSecond sends with the
//     given burst.
//  2. Make Notify wait for the limiter before every send, and return the
//     wait error (wrapped) if the context ends first.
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
