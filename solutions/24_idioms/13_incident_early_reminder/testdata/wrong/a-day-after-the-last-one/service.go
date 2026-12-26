// Wrong: AddDate(0, 0, 1) knows how long a day is. But it goes on from the last ring. A customer who wants 02:30 gets 03:30 on one Sunday in March, and from then on every night.

package reminder

import (
	"context"
	"time"
)

// Customer is somebody who wants to be reminded once a day.
type Customer struct {
	ID           int
	Hour, Minute int            // on the clock at home
	Zone         *time.Location // where home is
}

// Phones lets the phone of a customer ring.
type Phones interface {
	Ring(id int)
}

// Service reminds people of their tablets.
type Service struct {
	Phones Phones
}

// Remind reminds c every day until ctx ends. Each customer has a goroutine that runs it.
func (s *Service) Remind(ctx context.Context, c Customer) error {
	for at := next(time.Now(), c); ; at = at.AddDate(0, 0, 1) {
		if err := wait(ctx, time.Until(at)); err != nil {
			return err
		}
		s.Phones.Ring(c.ID)
	}
}

// wait returns after d, or with an error as soon as ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
