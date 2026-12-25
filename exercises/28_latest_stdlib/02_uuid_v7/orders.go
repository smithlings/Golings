// I AM NOT DONE

// Go 1.27 added a uuid package to the standard library (import "uuid").
// Before that, almost every Go service imported github.com/google/uuid.
//
//	id := uuid.New()          // the general-purpose choice
//	id := uuid.NewV7()        // time-ordered: sorts in creation order
//	u, err := uuid.Parse(s)   // validate input you did not generate
//
// Version 7 UUIDs start with a millisecond timestamp, so database indexes
// stay ordered and "newest first" is a sort by ID. The random hex strings
// NewOrderID makes now do not sort by time, and checking their length does
// not validate anything. The first digit of the third group is the version:
// the 7 in 01890a5d-ac96-774b-...
//
// Parse accepts several ways to write one UUID: in upper case, without dashes,
// in braces, or after urn:uuid:. As strings, and so as keys in a database,
// those are all different.
//
// Done when: IDs from NewOrderID sort in the order they were made and are
// in canonical lower-case 8-4-4-4-12 form, and ValidOrderID accepts those and
// rejects a UUID of another version, one written in another form, and anything
// that is not a UUID.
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
