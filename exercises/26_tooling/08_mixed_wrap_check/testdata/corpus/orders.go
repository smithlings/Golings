package corpus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const wrapFormat = "%s order %s: %w"

// Service holds the order logic between the HTTP handlers and the store.
type Service struct {
	Store   *Store
	Gateway *Gateway
	Log     *slog.Logger
	Now     func() time.Time
}

// Find returns one order.
func (s *Service) Find(id string) (Order, error) {
	o, err := s.Store.Get(id)
	if err != nil {
		return Order{}, fmt.Errorf("find order %s: %v", id, err)
	}
	return o, nil
}

// Checkout charges the customer for an open order and marks it paid. A
// busy gateway is retried up to three times, waiting as long as it asks.
func (s *Service) Checkout(ctx context.Context, id string) (Order, error) {
	o, err := s.Store.Get(id)
	if err != nil {
		return Order{}, fmt.Errorf(wrapFormat, "checkout", id, err)
	}
	if o.Status != StatusOpen {
		return Order{}, fmt.Errorf("checkout order %s: status is %s, want %s", id, o.Status, StatusOpen)
	}
	var cause error
	for range 3 {
		_, cause = s.Gateway.Charge(ctx, o)
		if cause == nil {
			return s.setStatus(o, StatusPaid)
		}
		if errors.Is(cause, ErrDeclined) {
			if _, err := s.setStatus(o, StatusDeclined); err != nil {
				s.Log.Warn("could not mark order declined", "order", id, "err", err)
			}
			return Order{}, fmt.Errorf(wrapFormat, "checkout", id, cause)
		}
		gwErr, ok := errors.AsType[*GatewayError](cause)
		if !ok {
			break
		}
		select {
		case <-time.After(gwErr.RetryAfter):
		case <-ctx.Done():
			return Order{}, fmt.Errorf("checkout order %s: %w", id, ctx.Err())
		}
	}
	return Order{}, fmt.Errorf("checkout order %s: %w", id, cause)
}

// setStatus moves o to status. When another request changed the order in
// the meantime, it reads the order again and retries once.
func (s *Service) setStatus(o Order, status Status) (Order, error) {
	o.Status = status
	updated, err := s.Store.Update(o, s.Now())
	if errors.Is(err, ErrConflict) {
		fresh, err := s.Store.Get(o.ID)
		if err != nil {
			return Order{}, fmt.Errorf("reread order %s: %w", o.ID, err)
		}
		fresh.Status = status
		updated, err = s.Store.Update(fresh, s.Now())
	}
	if err != nil {
		return Order{}, fmt.Errorf("set order %s to %s: %w", o.ID, status, err)
	}
	return updated, nil
}
