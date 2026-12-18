package audit

import "fmt"

// Event is one thing that happened to a user.
type Event interface {
	describe() string
	ledger() int
	needsReview() bool
}

type signup struct{ user string }

func (e signup) describe() string { return e.user + " signed up" }
func (signup) ledger() int        { return 0 }
func (signup) needsReview() bool  { return false }

type purchase struct {
	user  string
	cents int
}

func (e purchase) describe() string  { return e.user + " bought for " + money(e.cents) }
func (e purchase) ledger() int       { return -e.cents }
func (e purchase) needsReview() bool { return e.cents > 50000 }

type refund struct {
	user  string
	cents int
}

func (e refund) describe() string  { return e.user + " was refunded " + money(e.cents) }
func (e refund) ledger() int       { return e.cents }
func (e refund) needsReview() bool { return e.cents > 10000 }

// NewSignup is the event of a user signing up.
func NewSignup(user string) Event { return signup{user} }

// NewPurchase is the event of a user paying cents.
func NewPurchase(user string, cents int) Event { return purchase{user, cents} }

// NewRefund is the event of a user getting cents back.
func NewRefund(user string, cents int) Event { return refund{user, cents} }

func money(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Describe is the line a support agent reads.
func Describe(e Event) string { return e.describe() }

// Ledger is the change to the user's balance in cents: a purchase takes
// money, a refund gives it back.
func Ledger(e Event) int { return e.ledger() }

// NeedsReview says whether a person must look at the event: a purchase over
// 500.00 or a refund over 100.00.
func NeedsReview(e Event) bool { return e.needsReview() }
