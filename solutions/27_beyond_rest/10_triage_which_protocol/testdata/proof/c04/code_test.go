package c04

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSlowPrinterPrintsTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var tickets atomic.Int32
		shop := &Shop{print: func(context.Context, string) error {
			time.Sleep(time.Minute)
			tickets.Add(1)
			return nil
		}}
		send := func() (answered bool) { // waits 10 seconds, as the manual says
			done := make(chan struct{})
			go func() {
				defer close(done)
				shop.Paid(httptest.NewRecorder(), httptest.NewRequest("POST", "/paid", strings.NewReader(`{"order": "71"}`)))
			}()
			select {
			case <-done:
				return true
			case <-time.After(10 * time.Second):
				return false
			}
		}
		if send() || send() {
			t.Error("the shop answered in time")
		}
		time.Sleep(time.Hour)
		if n := tickets.Load(); n != 2 {
			t.Errorf("%d tickets for one order, want the 2 of the bug", n)
		}
	})
}
