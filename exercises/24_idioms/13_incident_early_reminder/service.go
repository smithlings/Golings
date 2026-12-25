// I AM NOT DONE

// Ticket 2093, from customer service, on Monday, 30 March 2026:
//
//	A customer in Hamburg takes her tablet when our app rings, every morning at
//	nine. Yesterday it rang at ten. She says that on a Sunday in October it rang at
//	eight, and then again at nine, and she nearly took two. All other days are
//	fine. Is it her phone?
//
// The colleague on call has collected what is known in service.log. Read the log and the
// code, and fill in PREDICT.md first.
//
// Done when: Remind, on a Service, lets the Phones ring for a Customer
//
//   - once a day, when the clock in the Customer's Zone shows Hour and Minute. This is so
//     on every day of every year, for each Zone, whatever the clock of the server shows.
//   - for the first time at the next such moment after Remind was called.
//   - once also on a day on which the clocks jump over this time, up to an hour before
//     or after it, and once on a day on which they show it twice. In some countries
//     they jump at midnight. No Customer lives where they jump by more than an hour.
//   - until ctx ends. Then Remind returns the error of ctx at once and rings no more.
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
	for {
		if err := wait(ctx, time.Until(next(time.Now(), c))); err != nil {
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
