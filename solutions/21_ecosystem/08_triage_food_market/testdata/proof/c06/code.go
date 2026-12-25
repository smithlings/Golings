package c06

import (
	"context"
	"fmt"

	"golang.org/x/time/rate"
)

type Texter struct {
	limiter *rate.Limiter
	send    func(ctx context.Context, phone, text string) error
}

func NewTexter(send func(ctx context.Context, phone, text string) error) *Texter {
	return &Texter{limiter: rate.NewLimiter(5, 1), send: send}
}

func (t *Texter) Text(ctx context.Context, phone, text string) error {
	if err := t.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("text to %s: %w", phone, err)
	}
	return t.send(ctx, phone, text)
}
