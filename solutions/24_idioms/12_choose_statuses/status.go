// An order goes through a few states, and other code asks about them:
// what to print, and whether the customer can still cancel. Each question
// is answered in a switch over the constants, and a switch does not say
// when you forget a case. Go does not warn about it either: a switch with
// a default compiles with a hole in it. Run the tests and see which status
// prints wrong.
//
// Done when: String names each Status (Pending, Paid, Shipped, Delivered)
// and says "unknown" for any other value, and CanCancel is true only for
// Pending and Paid.
package orders

// Status is where an order is in its life.
type Status int

const (
	Pending Status = iota
	Paid
	Shipped
	Delivered
)

// String returns the lower-case name of s, or "unknown" for a value that
// is not a status. A Status read from a database can be anything.
func (s Status) String() string {
	switch s {
	case Pending:
		return "pending"
	case Paid:
		return "paid"
	case Shipped:
		return "shipped"
	case Delivered:
		return "delivered"
	default:
		return "unknown"
	}
}

// CanCancel reports whether an order in status s can still be cancelled:
// only before it ships.
func (s Status) CanCancel() bool {
	switch s {
	case Pending, Paid:
		return true
	default:
		return false
	}
}
