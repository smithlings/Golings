//go:build stage2

// Stage 2 of 3. Eight guests in an evening are too few to live on. A table can now have
// one guest from 18:00 to 20:00 and the next one from 20:00 on. A Booking gets two new fields,
// From and To, with times such as "19:30". The last time is "24:00". At To, the table is
// free again.
// Reserve returns ErrTaken if somebody has the table at any moment between From and To. A
// booking without both times is still for the whole evening, "17:00" to "24:00", and
// Evening shows it with these times. If only one is there, or To is not after From, the error
// wraps a new ErrTimes. Evening sorts by table and then by time.
// FROM and TO are words of SQL, so give the columns other names, such as starts and ends.

package tables

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

type sitting struct {
	table    int
	guest    string
	from, to string
}

func (c computer) showsTimes(day string, want ...sitting) {
	c.t.Helper()
	all, err := c.Evening(c.t.Context(), day)
	if err != nil {
		c.t.Fatalf("Evening(%s): %v", day, err)
	}
	var got []sitting
	for _, b := range all {
		got = append(got, sitting{b.Table, b.Guest, b.From, b.To})
	}
	if !slices.Equal(got, want) {
		c.t.Errorf("Evening(%s) shows (table, guest, from, to)\n%v, want\n%v", day, got, want)
	}
}

func TestTwoGuestsInOneEvening(t *testing.T) {
	door, kitchen := twoComputers(t)
	door.reserve(Booking{Table: 3, Day: friday, Guest: "Lind", From: "20:00", To: "22:30"})
	kitchen.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor", From: "18:00", To: "20:00"})
	door.reserve(Booking{Table: 3, Day: friday, Guest: "Rossi", From: "22:30", To: "24:00"})
	door.reserve(Booking{Table: 2, Day: friday, Guest: "Baker"})
	kitchen.reserve(Booking{Table: 3, Day: saturday, Guest: "Okafor", From: "18:00", To: "20:00"})
	kitchen.showsTimes(friday, sitting{2, "Baker", "17:00", "24:00"},
		sitting{3, "Okafor", "18:00", "20:00"}, sitting{3, "Lind", "20:00", "22:30"}, sitting{3, "Rossi", "22:30", "24:00"})
}

func TestTakenForAWhile(t *testing.T) {
	door, kitchen := twoComputers(t)
	for i, tt := range []struct {
		from, to string
		free     bool
	}{
		{"19:00", "21:00", false}, // the same times
		{"18:00", "20:00", false},
		{"20:00", "22:00", false},
		{"18:00", "22:00", false}, // around it
		{"19:30", "20:00", false}, // inside
		{"19:00", "19:30", false},
		{"20:30", "21:00", false},
		{"18:00", "19:01", false},
		{"20:59", "22:00", false},
		{"", "", false},
		{"17:00", "19:00", true},
		{"21:00", "24:00", true},
	} {
		day := fmt.Sprintf("2026-04-%02d", i+1) // each case has an evening of its own
		door.reserve(Booking{Table: 3, Day: day, Guest: "Okafor", From: "19:00", To: "21:00"})
		_, err := kitchen.Reserve(t.Context(), Booking{Table: 3, Day: day, Guest: "Lind", From: tt.from, To: tt.to})
		if tt.free && err != nil {
			t.Errorf("table 3 is taken from 19:00 to 21:00, and a booking from %q to %q got %v, want the table", tt.from, tt.to, err)
		}
		if !tt.free && !errors.Is(err, ErrTaken) {
			t.Errorf("table 3 is taken from 19:00 to 21:00, and a booking from %q to %q got the error %v, want ErrTaken", tt.from, tt.to, err)
		}
	}
	door.reserve(Booking{Table: 3, Day: friday, Guest: "Baker"})
	door.refuses(ErrTaken, Booking{Table: 3, Day: friday, Guest: "Lind", From: "19:00", To: "21:00"})
}

func TestWrongTimes(t *testing.T) {
	door, _ := twoComputers(t)
	for _, times := range [][2]string{{"20:00", "18:00"}, {"20:00", "20:00"}, {"20:00", ""}, {"", "20:00"}} {
		door.refuses(ErrTimes, Booking{Table: 3, Day: friday, Guest: "Lind", From: times[0], To: times[1]})
	}
	door.shows(friday)
}

func TestTheOtherComputerIsInBetweenWithOtherTimes(t *testing.T) {
	inBetween(t, nil,
		func(door computer) error {
			_, err := door.Reserve(t.Context(), Booking{Table: 3, Day: friday, Guest: "door", From: "18:00", To: "20:00"})
			return err
		},
		Booking{Table: 3, Day: friday, Guest: "kitchen", From: "19:00", To: "21:00"})
}
