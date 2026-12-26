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

// info holds what is known about each status, indexed by the status.
var info = []struct {
	name   string
	cancel bool
}{
	Pending:   {"pending", true},
	Paid:      {"paid", true},
	Shipped:   {"shipped", false},
	Delivered: {"delivered", false},
}

func (s Status) known() bool {
	return s >= 0 && int(s) < len(info)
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
