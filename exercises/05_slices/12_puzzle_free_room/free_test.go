package freeroom

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const nine, six = 9 * 60, 18 * 60

// at makes a Span from two times such as 930 and 1100.
func at(from, to int) Span {
	return Span{from/100*60 + from%100, to/100*60 + to%100}
}

func show(spans []Span) string {
	if len(spans) == 0 {
		return "never"
	}
	var all []string
	for _, s := range spans {
		all = append(all, fmt.Sprintf("%d:%02d-%d:%02d", s.From/60, s.From%60, s.To/60, s.To%60))
	}
	return strings.Join(all, ", ")
}

func check(t *testing.T, what string, atLeast int, booked []Span, want ...Span) {
	t.Helper()
	before := slices.Clone(booked)
	got := Free(nine, six, atLeast, booked)
	if !slices.Equal(got, want) {
		t.Errorf("%s: open from 9:00 to 18:00, atLeast %d\nbooked %s\nfree   %s\nwant   %s", what, atLeast, show(before), show(got), show(want))
	}
	if !slices.Equal(booked, before) {
		t.Errorf("%s: the bookings were %s, and after Free they are %s", what, show(before), show(booked))
	}
}

func TestQuietDays(t *testing.T) {
	check(t, "no booking", 1, nil, at(900, 1800))
	check(t, "one booking", 1, []Span{at(1200, 1300)}, at(900, 1200), at(1300, 1800))
	check(t, "two bookings", 1, []Span{at(1000, 1100), at(1200, 1300)}, at(900, 1000), at(1100, 1200), at(1300, 1800))
}

func TestAnyOrder(t *testing.T) {
	check(t, "the later one first", 1, []Span{at(1500, 1600), at(1000, 1100)}, at(900, 1000), at(1100, 1500), at(1600, 1800))
}

func TestTouching(t *testing.T) {
	check(t, "one after the other", 1, []Span{at(1000, 1100), at(1100, 1200)}, at(900, 1000), at(1200, 1800))
	check(t, "from the first minute to the last", 1, []Span{at(900, 1100), at(1500, 1800)}, at(1100, 1500))
	check(t, "all day", 1, []Span{at(900, 1800)})
}

func TestOverlapping(t *testing.T) {
	check(t, "half an hour together", 1, []Span{at(1000, 1130), at(1100, 1200)}, at(900, 1000), at(1200, 1800))
	check(t, "the same twice", 1, []Span{at(1000, 1100), at(1000, 1100)}, at(900, 1000), at(1100, 1800))
}

func TestLessonInsideTheAfternoon(t *testing.T) {
	check(t, "a lesson inside", 1, []Span{at(1300, 1700), at(1400, 1500)}, at(900, 1300), at(1700, 1800))
	check(t, "two lessons inside", 1, []Span{at(1300, 1700), at(1330, 1400), at(1500, 1530)}, at(900, 1300), at(1700, 1800))
	check(t, "both begin together", 1, []Span{at(1300, 1700), at(1300, 1400)}, at(900, 1300), at(1700, 1800))
}

func TestOutsideTheOpeningHours(t *testing.T) {
	check(t, "before and after", 1, []Span{at(600, 700), at(2000, 2100)}, at(900, 1800))
	check(t, "over the edges", 1, []Span{at(800, 1000), at(1700, 1900)}, at(1000, 1700))
	check(t, "longer than the day", 1, []Span{at(800, 1900)})
	check(t, "up to the edges", 1, []Span{at(800, 900), at(1800, 1900)}, at(900, 1800))
}

func TestAtLeast(t *testing.T) {
	booked := []Span{at(930, 1000), at(1029, 1100), at(1200, 1731)}
	check(t, "short gaps", 30, booked, at(900, 930), at(1100, 1200))
	check(t, "short gaps", 29, booked, at(900, 930), at(1000, 1029), at(1100, 1200), at(1731, 1800))
	check(t, "longer than the day", 600, nil)
}

func TestOtherOpeningHours(t *testing.T) {
	booked := []Span{at(600, 800), at(1900, 2100)}
	want := []Span{at(800, 1900), at(2100, 2200)}
	if got := Free(7*60, 22*60, 1, booked); !slices.Equal(got, want) {
		t.Errorf("open from 7:00 to 22:00\nbooked %s\nfree   %s\nwant   %s", show(booked), show(got), show(want))
	}
}

// TestManyDays compares Free with a slow way: it asks for every single minute.
func TestManyDays(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 12))
	for range 3000 {
		var booked []Span
		for range r.IntN(6) {
			from := 480 + r.IntN(66)*10
			booked = append(booked, Span{from, from + 10 + r.IntN(20)*10})
		}
		atLeast := 1 + r.IntN(40)
		var want []Span
		begin := -1
		for minute := nine; minute <= six; minute++ {
			taken := minute == six || slices.ContainsFunc(booked, func(b Span) bool { return b.From <= minute && minute < b.To })
			if !taken && begin < 0 {
				begin = minute
			}
			if taken && begin >= 0 {
				if minute-begin >= atLeast {
					want = append(want, Span{begin, minute})
				}
				begin = -1
			}
		}
		if check(t, "a day at random", atLeast, booked, want...); t.Failed() {
			return
		}
	}
}
