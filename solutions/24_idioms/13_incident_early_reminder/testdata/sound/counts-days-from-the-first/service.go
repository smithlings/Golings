// Sound: takes the date on which it was called, and asks for that day and for each one after it. Each ring comes from the calendar and none from the one before, so a crooked day cannot bend the next.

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
	called := time.Now()
	year, month, day := called.In(c.Zone).Date()
	for ; ; day++ {
		at := time.Date(year, month, day, c.Hour, c.Minute, 0, 0, c.Zone)
		if !at.After(called) {
			continue // too late for today
		}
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
