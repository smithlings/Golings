package loans

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

var monday = time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC)

// newDesk returns a desk with three loans, all made on monday, and its clock.
func newDesk() (*Desk, *time.Time) {
	clock := monday
	d := NewDesk(func() time.Time { return clock })
	d.Lend("a1", "kim", "drill")
	d.Lend("a2", "kim", "ladder")
	d.Lend("a3", "lee", "sander")
	return d, &clock
}

// call sends one request and decodes the answer into v.
func call(t *testing.T, d *Desk, method, path string, v any) {
	t.Helper()
	w := httptest.NewRecorder()
	d.Routes().ServeHTTP(w, httptest.NewRequest(method, path, nil))
	if err := json.Unmarshal(w.Body.Bytes(), v); w.Code != 200 || err != nil {
		t.Fatalf("%s %s: status %d, %v", method, path, w.Code, err)
	}
}

func TestGet(t *testing.T) {
	d, _ := newDesk()
	var got Loan
	call(t, d, "GET", "/loans/a1", &got)
	if got.Tool != "drill" || !got.Due.Equal(monday.AddDate(0, 0, 14)) {
		t.Errorf("got %+v", got)
	}
}

func TestRenew(t *testing.T) {
	d, clock := newDesk()
	*clock = monday.AddDate(0, 0, 14) // the last day
	var got Loan
	call(t, d, "POST", "/loans/a1/renew", &got)
	if want := monday.AddDate(0, 0, 28); !got.Due.Equal(want) || got.Renewals != 1 {
		t.Errorf("got %+v, want it due on %v", got, want)
	}
}

func TestByMember(t *testing.T) {
	d, _ := newDesk()
	call(t, d, "POST", "/loans/a1/renew", new(Loan))
	var got []Loan
	call(t, d, "GET", "/members/kim/loans", &got)
	if len(got) != 2 || got[0].Tool != "ladder" || got[1].Tool != "drill" {
		t.Errorf("got %+v, want the ladder and then the drill", got)
	}
}
