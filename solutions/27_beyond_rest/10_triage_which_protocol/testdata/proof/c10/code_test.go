package c10

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

// night is a server that restarts, then is busy, and then has the report.
type night struct{ asked int }

func (n *night) RoundTrip(*http.Request) (*http.Response, error) {
	n.asked++
	w := httptest.NewRecorder()
	switch n.asked {
	case 1:
		return nil, errors.New("connection refused")
	case 2:
		w.WriteString("not yet")
	default:
		w.WriteString("finished")
	}
	return w.Result(), nil
}

func TestHearsOfTheReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		if err := Wait(t.Context(), &http.Client{Transport: &night{}}, "http://report.example.com"); err != nil {
			t.Error(err)
		}
		if got := time.Since(start); got != time.Minute {
			t.Errorf("the bell rang after %v, want 1m0s", got)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if err := Wait(ctx, &http.Client{Transport: &night{}}, "http://report.example.com"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Wait returned %v when its ctx ended", err)
		}
	})
}
