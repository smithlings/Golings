package parcel

import (
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

type slow struct{}

func (slow) RoundTrip(r *http.Request) (*http.Response, error) {
	select {
	case <-time.After(time.Minute):
		return &http.Response{StatusCode: 200, Body: http.NoBody, Request: r}, nil
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
}

func TestBookingAPallet(t *testing.T) {
	before := http.DefaultTransport
	http.DefaultTransport = slow{}
	defer func() { http.DefaultTransport = before }()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := Client{Key: "k"}.http().Get("http://carrier.example/pallet")
		waited, failed := time.Since(start), err != nil
		if wantTime, wantFailed := 10*time.Second, true; waited != wantTime || failed != wantFailed {
			t.Errorf("%v after %v", err, waited)
		}
	})
}
