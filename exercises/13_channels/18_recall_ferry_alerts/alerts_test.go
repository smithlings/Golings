package alerts

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// newBerth is a kind of notice that the screen does not know.
type newBerth struct {
	Ferry
	Berth int
}

var (
	hull   = Ferry{Time: "10:15", To: "Hull"}
	calais = Ferry{Time: "11:40", To: "Calais"}
	bergen = Ferry{Time: "18:00", To: "Bergen"}
)

// harbour returns a channel that has these notices in it and is closed.
func harbour(notices ...Notice) <-chan Notice {
	c := make(chan Notice, len(notices))
	for _, n := range notices {
		c <- n
	}
	close(c)
	return c
}

func collect(lines <-chan string) []string {
	var all []string
	for line := range lines {
		all = append(all, line)
	}
	return all
}

func TestWeekWithoutStorm(t *testing.T) {
	got := collect(Lines(t.Context(), harbour(Delay{hull, 20}, Delay{calais, 4}, Delay{bergen, 5}, Delay{hull, 0})))
	want := []string{"10:15 Hull: 20 minutes late", "18:00 Bergen: 5 minutes late"}
	if !slices.Equal(got, want) {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestDayWithStorm(t *testing.T) {
	got := collect(Lines(t.Context(), harbour(
		Delay{hull, 20}, Cancellation{calais, "storm"}, newBerth{bergen, 3},
		Delay{hull, 2}, Delay{bergen, 90})))
	want := []string{"10:15 Hull: 20 minutes late", "11:40 Calais: cancelled", "18:00 Bergen: 90 minutes late"}
	if !slices.Equal(got, want) {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestSeveralHarbours(t *testing.T) {
	got := collect(Lines(t.Context(), harbour(Delay{hull, 20}), harbour(), harbour(Delay{calais, 30})))
	slices.Sort(got)
	want := []string{"10:15 Hull: 20 minutes late", "11:40 Calais: 30 minutes late"}
	if !slices.Equal(got, want) {
		t.Errorf("Lines = %q, want %q in any order", got, want)
	}
}

func TestContextEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		quiet, busy := make(chan Notice), make(chan Notice)
		lines := Lines(ctx, quiet, busy)
		busy <- Delay{hull, 20}
		synctest.Wait()
		cancel() // nobody has taken the line for Hull
		time.Sleep(time.Second)
		if line, ok := <-lines; ok {
			t.Errorf("got %q after ctx has ended, want a closed channel", line)
		}
	})
}
