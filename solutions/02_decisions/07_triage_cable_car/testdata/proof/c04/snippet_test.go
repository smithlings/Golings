package c04

import "testing"

func TestGroupTicket(t *testing.T) {
	for field, want := range map[string]bool{"9": false, "10": true, "40": true, "41": false, "": false, "ten": false, "-12": false, "99999999999999999999": false, "-99999999999999999999": false} {
		if got := GroupTicket(field); got != want {
			t.Errorf("GroupTicket(%q) = %v", field, got)
		}
	}
}
