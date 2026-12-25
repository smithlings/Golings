package seatplan

import (
	"fmt"
	"strings"
	"testing"
)

// Every seat goes to another guest, so no two seats may be mixed up.
func TestFullRoom(t *testing.T) {
	for _, size := range []struct{ rows, seats int }{{5, 10}, {5, 14}, {12, 14}, {3, 120}, {120, 3}, {1, 1}} {
		p := New(size.rows, size.seats)
		name := func(row, seat int) string { return fmt.Sprintf("guest %d/%d", row, seat) }
		for row := 1; row <= size.rows; row++ {
			for seat := 1; seat <= size.seats; seat++ {
				if got := p.Guest(row, seat); got != "" {
					t.Fatalf("%d rows of %d: nobody reserved row %d, seat %d, and Guest returns %q", size.rows, size.seats, row, seat, got)
				}
				if !p.Reserve(row, seat, name(row, seat)) {
					t.Fatalf("%d rows of %d: row %d, seat %d is free, and Reserve returned false", size.rows, size.seats, row, seat)
				}
			}
		}
		for row := 1; row <= size.rows; row++ {
			for seat := 1; seat <= size.seats; seat++ {
				if got, want := p.Guest(row, seat), name(row, seat); got != want {
					t.Fatalf("%d rows of %d: Guest(%d, %d) = %q, want %q", size.rows, size.seats, row, seat, got, want)
				}
			}
		}
	}
}

func TestVeryLongRows(t *testing.T) {
	p := New(2, 1_000_002)
	for _, seat := range []int{11, 101, 1001, 10_001, 100_001, 1_000_001} {
		if !p.Reserve(1, seat, "Ada") {
			t.Fatalf("2 rows of 1,000,002: row 1, seat %d is free, and Reserve returned false", seat)
		}
	}
	if got := p.Guest(2, 1); got != "" {
		t.Errorf("2 rows of 1,000,002: only seats in row 1 are taken, and Guest(2, 1) = %q", got)
	}
}

func TestTaken(t *testing.T) {
	p := New(8, 14)
	p.Reserve(2, 13, "Ada")
	if p.Reserve(2, 13, "Ben") {
		t.Error("Reserve gave row 2, seat 13 to a second guest")
	}
	if got := p.Guest(2, 13); got != "Ada" {
		t.Errorf("after a refused Reserve, Guest(2, 13) = %q, want Ada", got)
	}
}

func TestNoSuchSeat(t *testing.T) {
	p := New(8, 14)
	for _, s := range []struct{ row, seat int }{{0, 1}, {1, 0}, {9, 1}, {1, 15}, {-1, 2}, {2, -1}, {14, 8}} {
		if p.Reserve(s.row, s.seat, "Ada") {
			t.Errorf("Reserve(%d, %d) = true in a room with 8 rows of 14", s.row, s.seat)
		}
		if got := p.Guest(s.row, s.seat); got != "" {
			t.Errorf("Guest(%d, %d) = %q in a room with 8 rows of 14, want no name", s.row, s.seat, got)
		}
	}
	if got := p.Picture(); strings.Contains(got, "#") {
		t.Errorf("only seats that do not exist were asked for, and the picture shows a taken one:\n%s", got)
	}
}

func TestPicture(t *testing.T) {
	p := New(3, 12)
	p.Reserve(1, 1, "Ada")
	p.Reserve(1, 12, "Ben")
	p.Reserve(3, 2, "Cleo")
	want := "#..........#\n............\n.#..........\n"
	if got := p.Picture(); got != want {
		t.Errorf("the picture is\n%swant\n%s", got, want)
	}
}
