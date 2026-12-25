package renewal

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // for computers that have no list of time zones
)

func TestRenewals(t *testing.T) {
	for _, tt := range []struct {
		start string
		want  string // the payments that follow
	}{
		{"2026-01-15", "2026-02-15 2026-03-15 2026-04-15"},
		{"2026-01-31", "2026-02-28 2026-03-31 2026-04-30 2026-05-31 2026-06-30 2026-07-31 2026-08-31 2026-09-30 2026-10-31 2026-11-30 2026-12-31 2027-01-31 2027-02-28"},
		{"2026-01-30", "2026-02-28 2026-03-30 2026-04-30"},
		{"2026-01-29", "2026-02-28 2026-03-29 2026-04-29"},
		{"2026-01-28", "2026-02-28 2026-03-28"},
		{"2028-01-31", "2028-02-29 2028-03-31"},
		{"2028-02-29", "2028-03-29 2028-04-29 2028-05-29 2028-06-29 2028-07-29 2028-08-29 2028-09-29 2028-10-29 2028-11-29 2028-12-29 2029-01-29 2029-02-28 2029-03-29"},
		{"2026-10-31", "2026-11-30 2026-12-31 2027-01-31 2027-02-28"},
		{"2026-12-01", "2027-01-01 2027-02-01"},
		{"2026-06-30", "2026-07-30 2026-08-30"},
		{"2026-05-31", ""},
	} {
		start, err := time.Parse(time.DateOnly, tt.start)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Fields(tt.want)
		var got []string
		for _, day := range Renewals(start, len(want)) {
			got = append(got, day.Format(time.DateOnly))
		}
		if strings.Join(got, " ") != tt.want {
			t.Errorf("start %s: the payments are due on\n%v, want\n%v", tt.start, got, want)
		}
	}
}

func TestClockAndLocation(t *testing.T) {
	theatre := time.FixedZone("theatre", 2*60*60)
	// In UTC it is still 30 January.
	start := time.Date(2026, time.January, 31, 0, 30, 15, 0, theatre)
	want := []time.Time{
		time.Date(2026, time.February, 28, 0, 30, 15, 0, theatre),
		time.Date(2026, time.March, 31, 0, 30, 15, 0, theatre),
	}
	got := Renewals(start, 2)
	if len(got) != len(want) {
		t.Fatalf("Renewals(start, 2) returned %d payments, want 2", len(got))
	}
	for i := range want {
		if got[i].String() != want[i].String() {
			t.Errorf("payment %d after %v is due at %v, want %v", i+1, start, got[i], want[i])
		}
	}
}

// In Berlin the clocks went forward on 29 March 2026 and back on 25 October.
func TestClocksChange(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.January, 31, 19, 30, 0, 0, berlin)
	got := Renewals(start, 12)
	if len(got) != 12 {
		t.Fatalf("Renewals(start, 12) returned %d payments, want 12", len(got))
	}
	for i, day := range got {
		if clock := day.Format("15:04"); clock != "19:30" || day.Location() != berlin {
			t.Errorf("start is %v, and payment %d is due at %v, want 19:30 in Berlin", start, i+1, day)
		}
		want := time.Date(2026, time.January+time.Month(i)+2, 0, 19, 30, 0, 0, berlin) // the last of the month
		if !day.Equal(want) {
			t.Errorf("start is %v, and payment %d is due at %v, want %v", start, i+1, day, want)
			return
		}
	}
}

// Where the clocks go forward, one clock time is missing on that day. In some places it is
// 02:30, and in others it is 00:30.
func TestClocksJumpOverTheTime(t *testing.T) {
	const layout = "2006-01-02 15:04"
	for _, tt := range []struct {
		zone, start string
		want        []string // two times mean: from the first to the second
	}{
		{"Europe/Berlin", "2026-01-29 02:30", []string{"2026-02-28 02:30", "2026-03-29 01:30/2026-03-29 03:30", "2026-04-29 02:30"}},
		{"America/Santiago", "2026-08-06 00:30", []string{"2026-09-05 23:30/2026-09-06 01:30", "2026-10-06 00:30"}},
		{"America/Havana", "2026-02-08 00:30", []string{"2026-03-07 23:30/2026-03-08 01:30", "2026-04-08 00:30"}},
		// The clocks jump on 1 October, and no payment is due on that day.
		{"Australia/Sydney", "2028-08-31 02:30", []string{"2028-09-30 02:30", "2028-10-31 02:30"}},
		{"Australia/Sydney", "2028-09-15 02:30", []string{"2028-10-15 02:30", "2028-11-15 02:30"}},
	} {
		zone, err := time.LoadLocation(tt.zone)
		if err != nil {
			t.Fatal(err)
		}
		start, err := time.ParseInLocation(layout, tt.start, zone)
		if err != nil {
			t.Fatal(err)
		}
		got := Renewals(start, len(tt.want))
		if len(got) != len(tt.want) {
			t.Fatalf("Renewals(start, %d) returned %d payments", len(tt.want), len(got))
		}
		for i, want := range tt.want {
			first, last, jump := strings.Cut(want, "/")
			due := got[i].Format(layout)
			if !jump && due != first {
				t.Errorf("%s, start %s: payment %d is due at %s, want %s", tt.zone, tt.start, i+1, due, want)
			}
			if jump && (due < first || due > last) {
				t.Errorf("%s, start %s: the clocks jump over the time of payment %d, and it is due at %s, want a time from %s to %s",
					tt.zone, tt.start, i+1, due, first, last)
			}
		}
	}
}
