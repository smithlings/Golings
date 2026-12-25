package c05

import "testing"

func TestBadgeChangesTheClub(t *testing.T) {
	c := &Club{members: []Member{{ID: 1, Rating: 1500, Name: "Mia"}}}
	if got := Badge(c, 1); got != "MIA (1500)" {
		t.Errorf("badge = %q", got)
	}
	if got := c.members[0].Name; got != "MIA" {
		t.Errorf("name = %q, want it changed", got)
	}
}
