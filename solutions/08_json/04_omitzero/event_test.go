package event

import (
	"testing"
	"time"
)

func TestEncode(t *testing.T) {
	start := time.Date(2026, time.March, 4, 18, 30, 0, 0, time.UTC)
	cases := []struct {
		in   Event
		want string
	}{
		{Event{Name: "launch"}, `{"name":"launch"}`},
		{Event{Name: "meetup", StartsAt: start}, `{"name":"meetup","starts_at":"2026-03-04T18:30:00Z"}`},
		{Event{Name: "retro", Tags: []string{"team"}}, `{"name":"retro","tags":["team"]}`},
	}
	for _, c := range cases {
		got, err := Encode(c.in)
		if err != nil {
			t.Fatalf("Encode(%+v) returned %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("Encode = %s\n          want %s", got, c.want)
		}
	}
}
