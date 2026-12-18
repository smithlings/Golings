// I AM NOT DONE

// An audit log records three kinds of events: a signup, a purchase and a
// refund. Describe turns one of them into the line a support agent reads.
// The refund line is wrong: it reads like a purchase.
//
// Done when: Describe gives "alice signed up", "alice bought for 12.50" and
// "alice was refunded 12.50" for the Event values that NewSignup,
// NewPurchase and NewRefund build.
package audit

import "fmt"

type kind int

const (
	signup kind = iota
	purchase
	refund
)

// Event is one thing that happened to a user.
type Event struct {
	kind  kind
	user  string
	cents int
}

// NewSignup is the event of a user signing up.
func NewSignup(user string) Event { return Event{kind: signup, user: user} }

// NewPurchase is the event of a user paying cents.
func NewPurchase(user string, cents int) Event {
	return Event{kind: purchase, user: user, cents: cents}
}

// NewRefund is the event of a user getting cents back.
func NewRefund(user string, cents int) Event {
	return Event{kind: refund, user: user, cents: cents}
}

func money(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Describe is the line a support agent reads.
func Describe(e Event) string {
	switch e.kind {
	case signup:
		return e.user + " signed up"
	case purchase:
		return e.user + " bought for " + money(e.cents)
	case refund:
		return e.user + " bought for " + money(e.cents)
	}
	return e.user + " did something"
}
