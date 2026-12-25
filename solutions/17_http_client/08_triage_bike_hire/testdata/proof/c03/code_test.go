package c03

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestALostAnswerChargesTwice(t *testing.T) {
	var booked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		booked = append(booked, string(body))
		if len(booked) == 1 {
			panic(http.ErrAbortHandler) // booked, and the answer never arrives
		}
	}))
	defer srv.Close()
	c := &Client{base: srv.URL}
	if err := c.Charge(t.Context(), "h-81", 450); err != nil {
		t.Fatal(err)
	}
	if len(booked) != 2 || booked[0] != booked[1] {
		t.Errorf("booked %q, want the same charge twice", booked)
	}
}
