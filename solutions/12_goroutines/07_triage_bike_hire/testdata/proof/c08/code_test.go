package c08

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestTheLastOneDecides(t *testing.T) {
	down := errors.New("server is down")
	for _, c := range []struct {
		name            string
		bikes, price    error
		bikesIn, costIn time.Duration
		want            error
	}{
		{"both work", nil, nil, 1, 2, nil},
		{"bikes fail first", down, nil, 1, 2, nil},
		{"bikes fail last", down, nil, 2, 1, down},
		{"price fails first", nil, down, 2, 1, nil},
		{"price fails last", nil, down, 1, 2, down},
	} {
		synctest.Test(t, func(t *testing.T) {
			_, err := LoadPage(func() (int, error) {
				time.Sleep(c.bikesIn * time.Second)
				return 0, c.bikes
			}, func() (int, error) {
				time.Sleep(c.costIn * time.Second)
				return 0, c.price
			})
			if err != c.want {
				t.Errorf("%s: %v, want %v", c.name, err, c.want)
			}
		})
	}
}
