//go:build stage3

// Stage 3 of 3. Guests call again: "Can we have the table at the window?" or "We come an
// hour later." You write Move(ctx, id, r). It gives the booking with this id the Table, Day,
// From and To of r, by the rules of Reserve. The booking keeps its id, which the guest has
// in a message, and its guest, whatever r says about these two.
// If the new place is not free, the error wraps ErrTaken, and the guest keeps the old one. If
// there is no booking with this id, it wraps a new ErrNoBooking. The restaurant is in an old
// house, and now and then the power goes out. Also then the guest has a table: the old
// one or the new one, never none and never both.

package tables

import (
	"errors"
	"testing"
)

func (c computer) move(id int64, r Booking) error {
	c.t.Helper()
	err := c.Move(c.t.Context(), id, r)
	c.alone("Move", err)
	c.idle("Move")
	return err
}

func TestMove(t *testing.T) {
	for _, to := range []sitting{
		{5, "Okafor", "18:00", "20:00"}, // another table
		{3, "Okafor", "19:00", "21:00"}, // an hour later, at the same table
		{3, "Okafor", "18:30", "19:30"},
		{3, "Okafor", "18:00", "20:00"}, // nothing changes
		{5, "Okafor", "20:00", "22:00"},
	} {
		door, kitchen := twoComputers(t)
		lind := door.reserve(Booking{Table: 5, Day: friday, Guest: "Lind", From: "17:00", To: "18:00"})
		okafor := door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor", From: "18:00", To: "20:00"})
		door.reserve(Booking{Table: 3, Day: saturday, Guest: "Rossi"})
		if err := kitchen.move(okafor, Booking{Table: to.table, Day: friday, From: to.from, To: to.to}); err != nil {
			t.Fatalf("the booking at table 3 from 18:00 to 20:00 should move to table %d from %s to %s, and Move returned %v", to.table, to.from, to.to, err)
		}
		if to.table == 5 {
			door.showsTimes(friday, sitting{5, "Lind", "17:00", "18:00"}, to)
			door.shows(friday, seat{lind, 5, "Lind"}, seat{okafor, 5, "Okafor"})
		} else {
			door.showsTimes(friday, to, sitting{5, "Lind", "17:00", "18:00"})
			door.shows(friday, seat{okafor, 3, "Okafor"}, seat{lind, 5, "Lind"})
		}
	}
}

func TestMoveToAnotherDay(t *testing.T) {
	door, kitchen := twoComputers(t)
	id := door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor", From: "18:00", To: "20:00"})
	if err := kitchen.move(id, Booking{ID: 77, Table: 3, Day: saturday, Guest: "somebody else"}); err != nil {
		t.Fatalf("Move to another day: %v", err)
	}
	door.shows(friday)
	door.shows(saturday, seat{id, 3, "Okafor"})
	door.showsTimes(saturday, sitting{3, "Okafor", "17:00", "24:00"})
	door.reserve(Booking{Table: 3, Day: friday, Guest: "Lind"}) // the old place is free
}

func TestCannotMove(t *testing.T) {
	door, _ := twoComputers(t)
	lind := door.reserve(Booking{Table: 5, Day: friday, Guest: "Lind", From: "19:00", To: "21:00"})
	okafor := door.reserve(Booking{Table: 6, Day: friday, Guest: "Okafor", From: "18:00", To: "20:00"})
	for _, tt := range []struct {
		what string
		id   int64
		to   Booking
		want error
	}{
		{"a table that is taken", okafor, Booking{Table: 5, Day: friday, From: "18:00", To: "20:00"}, ErrTaken},
		{"a table that is taken later", okafor, Booking{Table: 5, Day: friday}, ErrTaken},
		{"a table that is not there", okafor, Booking{Table: 9, Day: friday}, ErrNoTable},
		{"times that are wrong", okafor, Booking{Table: 5, Day: friday, From: "20:00", To: "18:00"}, ErrTimes},
		{"a free table, but nobody has this id", 4711, Booking{Table: 1, Day: friday}, ErrNoBooking},
	} {
		if err := door.move(tt.id, tt.to); !errors.Is(err, tt.want) {
			t.Errorf("Move to %s: error %v, want %q", tt.what, err, tt.want)
		}
		door.shows(friday, seat{lind, 5, "Lind"}, seat{okafor, 6, "Okafor"})
		door.showsTimes(friday, sitting{5, "Lind", "19:00", "21:00"}, sitting{6, "Okafor", "18:00", "20:00"})
	}
}

func TestTheOtherComputerIsInBetweenOfAMove(t *testing.T) {
	var id int64
	inBetween(t,
		func(door computer) { id = door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"}) },
		func(door computer) error {
			err := door.move(id, Booking{Table: 5, Day: friday, From: "18:00", To: "20:00"})
			if err != nil {
				door.showsTimes(friday, sitting{3, "Okafor", "17:00", "24:00"}, sitting{5, "kitchen", "19:00", "21:00"})
			}
			return err
		},
		Booking{Table: 5, Day: friday, Guest: "kitchen", From: "19:00", To: "21:00"})
}

// One statement of Move fails, and the database is there again for the next one.
func TestOneStatementOfMoveFails(t *testing.T) {
	for _, taken := range []bool{false, true} {
		var id int64
		oneFails(t,
			func(door computer) {
				id = door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"})
				if taken {
					door.reserve(Booking{Table: 5, Day: friday, Guest: "Lind"})
				}
			},
			func(door computer) error { return door.Move(t.Context(), id, Booking{Table: 5, Day: friday}) },
			func(door computer, failure, err error) {
				want := []sitting{{3, "Okafor", "17:00", "24:00"}}
				if taken {
					want = append(want, sitting{5, "Lind", "17:00", "24:00"})
				} else if err == nil {
					want[0].table = 5
				}
				if errors.Is(err, ErrNoBooking) || errors.Is(err, ErrNoTable) || errors.Is(err, ErrTaken) && !taken || err == nil && taken {
					t.Errorf("a statement of Move failed with %q, table 5 was taken: %v, and Move returned %v, want the error of the database", failure, taken, err)
				}
				door.showsTimes(friday, want...)
			})
	}
}

// The power goes out just before one of the statements of Move, and a computer that
// starts afterwards looks at the evening. Each statement has its turn.
func TestThePowerGoesOut(t *testing.T) {
	for n := 1; ; n++ {
		l := &line{path: newFile(t), stopAt: -1}
		door := open(t, l)
		id := door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"})
		l.start(n, nil)
		moved := door.Move(t.Context(), id, Booking{Table: 5, Day: friday})
		cut := l.seen >= n
		door.db.Close()

		after := open(t, &line{path: l.path, stopAt: -1})
		all, err := after.Evening(t.Context(), friday)
		if err != nil {
			t.Fatal(err)
		}
		if len(all) != 1 || all[0].ID != id || all[0].Guest != "Okafor" {
			t.Fatalf("booking %d of Okafor should move from table 3 to 5. The power went out before statement %d of Move, and afterwards the evening shows %+v, want this one booking", id, n, all)
		}
		if moved == nil && all[0].Table != 5 {
			t.Fatalf("Move returned nil, and the booking is still at table %d, want 5", all[0].Table)
		}
		if !cut {
			return
		}
		if errors.Is(moved, ErrTaken) || errors.Is(moved, ErrNoBooking) {
			t.Fatalf("the power went out before statement %d, and Move returned %v, want the error of the database", n, moved)
		}
	}
}
