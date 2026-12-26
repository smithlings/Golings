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
		return e.user + " was refunded " + money(e.cents)
	}
	return e.user + " did something"
}

// Ledger is the change to the user's balance in cents: a purchase takes
// money, a refund gives it back.
func Ledger(e Event) int {
	switch e.kind {
	case purchase:
		return -e.cents
	case refund:
		return e.cents
	}
	return 0
}

// NeedsReview says whether a person must look at the event: a purchase over
// 500.00 or a refund over 100.00.
func NeedsReview(e Event) bool {
	switch e.kind {
	case purchase:
		return e.cents > 50000
	case refund:
		return e.cents > 10000
	}
	return false
}
