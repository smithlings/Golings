package c04

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestTheErrorIsReplaced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		page, err := LoadPage(func() (int, error) {
			time.Sleep(time.Second)
			return 0, errors.New("server is down")
		}, func() (int, error) {
			time.Sleep(2 * time.Second)
			return 250, nil
		})
		if err != nil || page != (Page{Bikes: 0, Price: 250}) {
			t.Errorf("got %+v, %v, want a page with 0 bikes and no error", page, err)
		}
	})
}
