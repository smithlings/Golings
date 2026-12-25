package orders

import (
	"slices"
	"strings"
	"testing"
)

func TestNewOrderIDSortsByCreation(t *testing.T) {
	ids := make([]string, 200)
	for i := range ids {
		ids[i] = NewOrderID()
	}
	if !slices.IsSorted(ids) {
		t.Error("order IDs do not sort in creation order")
	}
	if got := ids[0]; len(got) != 36 || strings.Count(got, "-") != 4 {
		t.Errorf("NewOrderID() = %q, want the canonical 8-4-4-4-12 UUID form", got)
	}
}

func TestValidOrderID(t *testing.T) {
	if id := NewOrderID(); !ValidOrderID(id) {
		t.Errorf("ValidOrderID(%q) = false for an ID NewOrderID made", id)
	}
	bad := []string{
		"",
		"f81d4fae-7dec-11d0-a765-00a0c91e6bf6", // a valid UUID, but version 1
		"0123456789abcdef0123456789abcdefXXXX", // right length, not a UUID
		"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",     // 32 characters
		"01890a5d-ac96-774b-bcce-b302099a8057-trailing", // trailing junk
		"01890A5D-AC96-774B-BCCE-B302099A8057",          // the same UUID in other forms
		"01890a5dac96774bbcceb302099a8057",
		"{01890a5d-ac96-774b-bcce-b302099a8057}",
		"urn:uuid:01890a5d-ac96-774b-bcce-b302099a8057",
	}
	for _, s := range bad {
		if ValidOrderID(s) {
			t.Errorf("ValidOrderID(%q) = true, want false", s)
		}
	}
	if !ValidOrderID("01890a5d-ac96-774b-bcce-b302099a8057") {
		t.Error("ValidOrderID rejected a well-formed version 7 UUID")
	}
}
