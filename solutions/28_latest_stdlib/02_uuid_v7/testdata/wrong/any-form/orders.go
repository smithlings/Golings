// Wrong: one order can be written in five ways that all count as valid.

package orders

import "uuid"

// NewOrderID returns an ID for a new order. IDs must sort in the order they
// were created.
func NewOrderID() string {
	return uuid.NewV7().String()
}

// ValidOrderID reports whether s looks like an ID that NewOrderID made.
func ValidOrderID(s string) bool {
	u, err := uuid.Parse(s)
	return err == nil && u[6]>>4 == 7
}
