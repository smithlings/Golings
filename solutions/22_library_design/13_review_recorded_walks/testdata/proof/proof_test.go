package proof

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	next "github.com/smithlings/golings/solutions/22_library_design/13_review_recorded_walks/testdata/after"
	last "github.com/smithlings/golings/solutions/22_library_design/13_review_recorded_walks/testdata/before"
)

// race has a rest of ten minutes and one of twenty.
const race = "0 0\n60 100\n660 105\n720 200\n1920 205\n1980 300\n"

func TestTheLimitIsNeverUsed(t *testing.T) {
	walk, err := next.ReadWith(strings.NewReader(race), next.Options{MaxPoints: 2})
	if err != nil || errors.Is(err, next.ErrTooLong) || len(walk.Points()) != 6 {
		t.Errorf("got %v, want all six points in spite of the limit", err)
	}
}

func TestDurationOfAnOldProgramChanges(t *testing.T) {
	a, errA := last.Read(strings.NewReader(race))
	b, errB := next.Read(strings.NewReader(race))
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if a.Duration() != 33*time.Minute || b.Duration() != 3*time.Minute {
		t.Errorf("before %v, after %v, want 33m and 3m", a.Duration(), b.Duration())
	}
}

func TestPausesCanBeChangedFromOutside(t *testing.T) {
	walk, err := next.Read(strings.NewReader(race))
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(walk.Pauses(), func(a, b next.Pause) int { return cmp.Compare(b.Length, a.Length) })
	if got := walk.Pauses(); got[0].Length != 20*time.Minute {
		t.Errorf("Pauses = %v, want them in the order that the caller made", got)
	}
	clear(walk.Pauses())
	if got := walk.Duration(); got != 33*time.Minute {
		t.Errorf("Duration = %v, want it changed to 33m", got)
	}
	clear(walk.Points())
	if got := walk.Points(); got[5].Metres != 300 {
		t.Errorf("Points = %v, want them unharmed", got)
	}
}

func TestOptionsOfTheCallerStay(t *testing.T) {
	var o next.Options
	walk, err := next.ReadWith(strings.NewReader(race), o)
	if err != nil || o != (next.Options{}) || len(walk.Pauses()) != 2 {
		t.Errorf("options %+v, %v", o, err)
	}
}

func TestStatsHasOneMoreField(t *testing.T) {
	walk, err := next.Read(strings.NewReader(race))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := walk.Stats(), (next.Stats{Points: 6, Metres: 300, Pauses: 2}); got != want {
		t.Errorf("Stats = %+v, want %+v", got, want)
	}
}

func TestWithoutPoints(t *testing.T) {
	walk, err := next.Read(strings.NewReader(""))
	if err != nil || walk.Duration() != 0 || walk.Stats() != (next.Stats{}) {
		t.Errorf("empty recording: %v", err)
	}
}

func TestOnePointEveryFiveMinutes(t *testing.T) {
	const slow = "0 0\n300 400\n600 800\n900 1200\n" // never stands still
	a, errA := last.Read(strings.NewReader(slow))
	b, errB := next.Read(strings.NewReader(slow))
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if n := len(b.Pauses()); n != 3 || a.Duration() != 15*time.Minute || b.Duration() != 0 {
		t.Errorf("%d pauses, before %v, after %v, want 3, 15m and 0", n, a.Duration(), b.Duration())
	}
}
