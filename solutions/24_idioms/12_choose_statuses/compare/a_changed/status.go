// Package orders names the states an order goes through.
package orders

import (
	"fmt"
	"slices"
)

// Status is where an order is in its life.
type Status int

const (
	Pending Status = iota
	Paid
	Shipped
	Delivered
	Refunded
)

// all lists every status in the order the support page shows them.
var all = []Status{Pending, Paid, Shipped, Delivered, Refunded}

// All returns every status, in order.
func All() []Status {
	return slices.Clone(all)
}

// Parse is the reverse of String: it finds the status with the given name.
func Parse(name string) (Status, error) {
	for _, s := range all {
		if s.String() == name {
			return s, nil
		}
	}
	return 0, fmt.Errorf("unknown status %q", name)
}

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
	case Refunded:
		return "refunded"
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
