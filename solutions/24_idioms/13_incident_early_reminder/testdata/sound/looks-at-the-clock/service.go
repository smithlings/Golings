// Sound: wakes up every minute and looks at the clock at home, as a person would. No arithmetic with days at all, and it also survives somebody setting the clock of the server. The price is 1440 wake-ups a day for each customer.

package reminder

import (
	"context"
	"fmt"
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
	want := fmt.Sprintf("%02d:%02d", c.Hour, c.Minute)
	home := time.Now().In(c.Zone)
	today := home.Format(time.DateOnly)
	done := "" // the last day that needs no ring any more
	if home.Format("15:04") >= want {
		done = today
	}
	for {
		now := time.Now()
		if err := wait(ctx, now.Truncate(time.Minute).Add(time.Minute).Sub(now)); err != nil {
			return err
		}
		home := time.Now().In(c.Zone)
		day, clock := home.Format(time.DateOnly), home.Format("15:04")
		if day != today {
			if done != today { // the clocks jumped over the end of that day
				s.Phones.Ring(c.ID)
			}
			today = day
		}
		if day == done || clock < want {
			continue
		}
		done = day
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
