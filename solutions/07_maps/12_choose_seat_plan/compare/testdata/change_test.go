package seatplan

import (
	"slices"
	"testing"
)

func TestField(t *testing.T) {
	p := NewField()
	places := [][2]int{{12, 3}, {-4, 7}, {0, 0}, {2_000_000_000, -2_000_000_000}, {12, -3}}
	for _, at := range places {
		if !p.Reserve(at[0], at[1], "Ada") {
			t.Errorf("Reserve(%d, %d) = false on an empty field", at[0], at[1])
		}
		if p.Reserve(at[0], at[1], "Ben") {
			t.Errorf("Reserve(%d, %d) gave the place away twice", at[0], at[1])
		}
		if got := p.Guest(at[0], at[1]); got != "Ada" {
			t.Errorf("Guest(%d, %d) = %q, want Ada", at[0], at[1], got)
		}
	}
	if got := p.Guest(5, 5); got != "" {
		t.Errorf("Guest(5, 5) = %q, want no name", got)
	}
	want := [][2]int{{-4, 7}, {0, 0}, {12, -3}, {12, 3}, {2_000_000_000, -2_000_000_000}}
	if got := p.Taken(); !slices.Equal(got, want) {
		t.Errorf("Taken() = %v, want %v", got, want)
	}
}

func TestRoomAsBefore(t *testing.T) {
	p := New(2, 14)
	p.Reserve(2, 3, "Ada")
	p.Reserve(1, 13, "Ben")
	if p.Reserve(3, 1, "Cleo") {
		t.Error("Reserve(3, 1) = true in a room with 2 rows")
	}
	if got, want := p.Taken(), [][2]int{{1, 13}, {2, 3}}; !slices.Equal(got, want) {
		t.Errorf("Taken() = %v, want %v", got, want)
	}
	if got, want := p.Picture(), "............#.\n..#...........\n"; got != want {
		t.Errorf("the picture is\n%swant\n%s", got, want)
	}
}
