package c04

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

type Location struct{ Lat, Lon float64 }

type Client struct{}

// Location takes as long as one request to the lock service.
func (c *Client) Location(context.Context, string) (Location, error) {
	time.Sleep(50 * time.Millisecond)
	return Location{}, nil
}

func TestADistrictTakesFifteenSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		took := func(bikes int) time.Duration {
			start := time.Now()
			if _, err := new(Client).Locations(t.Context(), slices.Repeat([]string{"b"}, bikes)); err != nil {
				t.Fatal(err)
			}
			return time.Since(start)
		}
		if d := took(4); d != 200*time.Millisecond {
			t.Errorf("4 bikes took %v", d)
		}
		if d := took(300); d != 15*time.Second {
			t.Errorf("300 bikes took %v", d)
		}
	})
}
