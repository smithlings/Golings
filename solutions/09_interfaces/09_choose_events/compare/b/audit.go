package audit

import "fmt"

// Event is one thing that happened to a user.
type Event interface {
	describe() string
}

type signup struct{ user string }

func (e signup) describe() string { return e.user + " signed up" }

type purchase struct {
	user  string
	cents int
}

func (e purchase) describe() string { return e.user + " bought for " + money(e.cents) }

type refund struct {
	user  string
	cents int
}

func (e refund) describe() string { return e.user + " was refunded " + money(e.cents) }

// NewSignup is the event of a user signing up.
func NewSignup(user string) Event { return signup{user} }

// NewPurchase is the event of a user paying cents.
func NewPurchase(user string, cents int) Event { return purchase{user, cents} }

// NewRefund is the event of a user getting cents back.
func NewRefund(user string, cents int) Event { return refund{user, cents} }

func money(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Describe is the line a support agent reads.
func Describe(e Event) string { return e.describe() }
