// I AM NOT DONE

// Go 1.27 added a uuid package to the standard library (import "uuid").
// Before that, almost every Go service imported github.com/google/uuid.
//
//	id := uuid.NewV7()        // time-ordered: sorts in creation order
//	id := uuid.New()          // the general-purpose choice
//	u, err := uuid.Parse(s)   // validate input you did not generate
//	a.Compare(b)              // -1, 0, +1, for slices.SortFunc
//
// Version 7 UUIDs start with a millisecond timestamp, so database indexes
// stay ordered and "newest first" is a sort by ID. The random hex strings
// NewOrderID makes now do not sort by time, and checking their length does
// not validate anything.
//
// A UUID is 16 bytes, and its version number sits in the high four bits of
// byte 6.
//
// Done when: IDs from NewOrderID sort in the order they were made and are
// in canonical 8-4-4-4-12 form, and ValidOrderID accepts those and rejects
// anything that is not a version 7 UUID.
package orders

import (
	"crypto/rand"
	"encoding/hex"
)

// NewOrderID returns an ID for a new order. IDs must sort in the order they
// were created.
func NewOrderID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ValidOrderID reports whether s looks like an ID that NewOrderID made.
func ValidOrderID(s string) bool {
	return len(s) == 32
}
