package reminder

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
	_ "time/tzdata" // for computers that have no list of time zones
)

// tooMany is more than any of these tests needs.
const tooMany = 20

// diary writes down when a phone rang. If it rings without a pause, stop ends the test.
type diary struct {
	id    int
	rings []time.Time
	stop  func()
}

func (d *diary) Ring(id int) {
	if id == d.id {
		d.rings = append(d.rings, time.Now())
	}
	if len(d.rings) >= tooMany {
		d.stop()
	}
}

// rings lets Remind run from one moment to another, both on the clock in zone, and returns
// what that clock showed whenever the phone rang.
func rings(t *testing.T, zone string, hour, minute int, from, to string) []string {
	t.Helper()
	home, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	begin, end := at(t, from, home), at(t, to, home)
	d := &diary{id: 7}
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(time.Until(begin)) // the clock of a test is fast
		ctx, cancel := context.WithDeadline(t.Context(), end)
		defer cancel()
		d.stop = cancel
		s := &Service{Phones: d}
		err := s.Remind(ctx, Customer{ID: 7, Hour: hour, Minute: minute, Zone: home})
		if len(d.rings) >= tooMany {
			return
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("ctx ended, and Remind returned %v, want context.DeadlineExceeded", err)
		}
		if late := time.Since(end); late != 0 {
			t.Errorf("Remind returned %v after ctx had ended, want at once", late)
		}
	})
	if n := len(d.rings); n >= tooMany {
		t.Fatalf("%s, a customer who wants %02d:%02d, and Remind was called at %s: the phone rang %d times, the last two times at %s and %s, and the test stopped it. Is the next moment always after now?",
			zone, hour, minute, from, n, d.rings[n-2].In(home).Format("Mon 02 Jan 15:04:05"), d.rings[n-1].In(home).Format("Mon 02 Jan 15:04:05"))
	}
	var got []string
	for _, r := range d.rings {
		got = append(got, r.In(home).Format("Mon 02 Jan 15:04"))
	}
	return got
}

func at(t *testing.T, s string, zone *time.Location) time.Time {
	t.Helper()
	m, err := time.ParseInLocation("2006-01-02 15:04", s, zone)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestOrdinaryDays(t *testing.T) {
	for _, tt := range []struct {
		what, from, to string
		want           []string
	}{
		{"called before nine", "2026-01-30 08:59", "2026-02-02 08:00", []string{"Fri 30 Jan 09:00", "Sat 31 Jan 09:00", "Sun 01 Feb 09:00"}},
		{"called after nine", "2026-12-30 09:30", "2027-01-01 12:00", []string{"Thu 31 Dec 09:00", "Fri 01 Jan 09:00"}},
		{"ctx ends before the first time", "2026-01-30 09:30", "2026-01-31 08:59", nil},
	} {
		if got := rings(t, "Europe/Berlin", 9, 0, tt.from, tt.to); !slices.Equal(got, tt.want) {
			t.Errorf("Remind for 09:00, %s, at %s: the phone rang at\n%q, want\n%q", tt.what, tt.from, got, tt.want)
		}
	}
}

func TestClocksChange(t *testing.T) {
	for _, tt := range []struct {
		zone         string
		hour, minute int
		from, to     string
		want         []string
	}{
		{"Europe/Berlin", 9, 0, "2026-03-28 08:00", "2026-03-31 08:00",
			[]string{"Sat 28 Mar 09:00", "Sun 29 Mar 09:00", "Mon 30 Mar 09:00"}},
		{"Europe/Berlin", 9, 0, "2025-10-25 08:00", "2025-10-28 08:00",
			[]string{"Sat 25 Oct 09:00", "Sun 26 Oct 09:00", "Mon 27 Oct 09:00"}},
		{"Europe/Berlin", 21, 15, "2027-03-26 23:00", "2027-03-29 23:00",
			[]string{"Sat 27 Mar 21:15", "Sun 28 Mar 21:15", "Mon 29 Mar 21:15"}},
		{"America/New_York", 9, 0, "2026-03-07 08:00", "2026-03-10 08:00",
			[]string{"Sat 07 Mar 09:00", "Sun 08 Mar 09:00", "Mon 09 Mar 09:00"}},
		{"America/New_York", 9, 0, "2026-10-31 08:00", "2026-11-03 08:00",
			[]string{"Sat 31 Oct 09:00", "Sun 01 Nov 09:00", "Mon 02 Nov 09:00"}},
		// On Lord Howe, an island near Australia, the clocks move by half an hour.
		{"Australia/Lord_Howe", 9, 0, "2026-04-04 08:00", "2026-04-07 08:00",
			[]string{"Sat 04 Apr 09:00", "Sun 05 Apr 09:00", "Mon 06 Apr 09:00"}},
		// Here they never move.
		{"Asia/Kolkata", 9, 0, "2026-03-28 08:00", "2026-03-31 08:00",
			[]string{"Sat 28 Mar 09:00", "Sun 29 Mar 09:00", "Mon 30 Mar 09:00"}},
	} {
		if got := rings(t, tt.zone, tt.hour, tt.minute, tt.from, tt.to); !slices.Equal(got, tt.want) {
			t.Errorf("%s, a customer who wants %02d:%02d: the phone rang at\n%q, want\n%q", tt.zone, tt.hour, tt.minute, got, tt.want)
		}
	}
}

// At night the clocks jump over some times and show others twice.
func TestTimeThatIsMissingOrThereTwice(t *testing.T) {
	for _, tt := range []struct {
		zone         string
		hour, minute int
		from, to     string
		before       []string
		first, last  string // the phone may ring once from first to last, when the clocks change
		after        []string
	}{
		{"Europe/Berlin", 2, 30, "2026-03-28 12:00", "2026-03-31 12:00", nil,
			"2026-03-29 01:30", "2026-03-29 03:30", []string{"Mon 30 Mar 02:30", "Tue 31 Mar 02:30"}},
		{"America/New_York", 2, 30, "2026-03-07 12:00", "2026-03-10 12:00", nil,
			"2026-03-08 01:30", "2026-03-08 03:30", []string{"Mon 09 Mar 02:30", "Tue 10 Mar 02:30"}},
		{"Europe/Berlin", 2, 30, "2026-10-24 12:00", "2026-10-27 12:00", nil,
			"2026-10-25 02:30", "2026-10-25 02:30", []string{"Mon 26 Oct 02:30", "Tue 27 Oct 02:30"}},
		// In Chile and in Cuba the first hour of a day is missing.
		{"America/Santiago", 0, 30, "2026-09-04 12:00", "2026-09-08 12:00", []string{"Sat 05 Sep 00:30"},
			"2026-09-05 23:30", "2026-09-06 01:30", []string{"Mon 07 Sep 00:30", "Tue 08 Sep 00:30"}},
		{"America/Santiago", 0, 30, "2026-09-05 12:00", "2026-09-08 12:00", nil,
			"2026-09-05 23:30", "2026-09-06 01:30", []string{"Mon 07 Sep 00:30", "Tue 08 Sep 00:30"}},
		{"America/Havana", 0, 0, "2026-03-06 12:00", "2026-03-10 12:00", []string{"Sat 07 Mar 00:00"},
			"2026-03-07 23:00", "2026-03-08 01:00", []string{"Mon 09 Mar 00:00", "Tue 10 Mar 00:00"}},
		// In Greenland it is the last one.
		{"America/Nuuk", 23, 30, "2026-03-27 12:00", "2026-03-30 23:50", []string{"Fri 27 Mar 23:30"},
			"2026-03-28 22:30", "2026-03-29 00:30", []string{"Sun 29 Mar 23:30", "Mon 30 Mar 23:30"}},
	} {
		got := rings(t, tt.zone, tt.hour, tt.minute, tt.from, tt.to)
		n := len(tt.before)
		ok := len(got) == n+1+len(tt.after) && slices.Equal(got[:n], tt.before) && slices.Equal(got[n+1:], tt.after)
		if ok {
			ring, err := time.Parse("2006 Mon 02 Jan 15:04", tt.from[:4]+" "+got[n])
			if err != nil {
				t.Fatal(err)
			}
			clock := ring.Format("2006-01-02 15:04")
			ok = tt.first <= clock && clock <= tt.last
		}
		if !ok {
			t.Errorf("%s, a customer who wants %02d:%02d, and the clocks change: the phone rang at\n%q, want\n%q, then once from %s to %s, and then\n%q",
				tt.zone, tt.hour, tt.minute, got, tt.before, tt.first, tt.last, tt.after)
		}
	}
}
