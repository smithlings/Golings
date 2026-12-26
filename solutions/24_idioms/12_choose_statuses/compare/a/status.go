// Package orders names the states an order goes through.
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
