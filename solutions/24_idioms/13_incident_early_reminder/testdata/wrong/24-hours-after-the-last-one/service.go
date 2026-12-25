// Wrong: goes on from the last ring with 24 hours. The phone now rings once a day, and at ten for the whole summer.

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
	for at := next(time.Now(), c); ; at = at.Add(24 * time.Hour) {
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
