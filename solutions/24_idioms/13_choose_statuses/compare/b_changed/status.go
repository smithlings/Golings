// Package orders names the states an order goes through.
package orders

import "fmt"

// Status is where an order is in its life.
type Status int

const (
	Pending Status = iota
	Paid
	Shipped
	Delivered
	Refunded
)

// info holds what is known about each status, indexed by the status and in
// the order the support page shows them.
var info = []struct {
	name   string
	cancel bool
}{
	Pending:   {"pending", true},
	Paid:      {"paid", true},
	Shipped:   {"shipped", false},
	Delivered: {"delivered", false},
	Refunded:  {"refunded", false},
}

func (s Status) known() bool {
	return s >= 0 && int(s) < len(info)
}

// All returns every status, in order.
func All() []Status {
	out := make([]Status, len(info))
	for i := range out {
		out[i] = Status(i)
	}
	return out
}

// Parse is the reverse of String: it finds the status with the given name.
func Parse(name string) (Status, error) {
	for i, e := range info {
		if e.name == name {
			return Status(i), nil
		}
	}
	return 0, fmt.Errorf("unknown status %q", name)
}

// String returns the lower-case name of s, or "unknown" for a value that
// is not a status. A Status read from a database can be anything.
func (s Status) String() string {
	if !s.known() {
		return "unknown"
	}
	return info[s].name
}

// CanCancel reports whether an order in status s can still be cancelled:
// only before it ships.
func (s Status) CanCancel() bool {
	return s.known() && info[s].cancel
}
