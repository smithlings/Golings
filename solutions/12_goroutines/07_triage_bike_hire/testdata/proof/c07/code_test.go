package c07

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestReturnsBeforeTheMailIsSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sent := make(chan string, 1)
		err := CloseDay("41 rides", func(string) error { return nil }, func(report string) error {
			time.Sleep(2 * time.Second)
			sent <- report
			return nil
		})
		if err != nil || len(sent) != 0 {
			t.Errorf("%v, %d mails when CloseDay returned", err, len(sent))
		}
		// A program that went on running would have sent it.
		if got := <-sent; got != "41 rides" {
			t.Errorf("sent %q", got)
		}
	})
}
