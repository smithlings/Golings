package proof

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	loans "github.com/smithlings/golings/solutions/18_http_server/12_review_tool_loans/testdata/after"
)

var monday = time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC)

// shed has two tools lent to kim, the drill on monday and the ladder on tuesday.
func shed(clock *time.Time) http.Handler {
	d := loans.NewDesk(func() time.Time { return *clock })
	*clock = monday
	d.Lend("a1", "kim", "drill")
	*clock = monday.AddDate(0, 0, 1)
	d.Lend("a2", "kim", "ladder")
	return d.Routes()
}

func serve(w http.ResponseWriter, h http.Handler, method, path string) {
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
}

// meanwhile lets another request in after the lock is free and before the
// answer is encoded.
type meanwhile struct {
	*httptest.ResponseRecorder
	do func()
}

func (m meanwhile) WriteHeader(code int) {
	m.do()
	m.ResponseRecorder.WriteHeader(code)
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("%v in %s", err, w.Body)
	}
	return v
}

func TestThePrinterFindsNoDueField(t *testing.T) {
	w := httptest.NewRecorder()
	serve(w, shed(new(time.Time)), "GET", "/loans/a1")
	fields := decode[map[string]any](t, w)
	if _, ok := fields["due"]; ok {
		t.Errorf("due is still there: %v", fields)
	}
	// The new field is an addition. The other names have not changed.
	for _, name := range []string{"id", "member", "tool", "renewals"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("%s is missing: %v", name, fields)
		}
	}
}

func TestTwoClicksGiveFourWeeks(t *testing.T) {
	var clock time.Time
	h := shed(&clock)
	clock = monday.AddDate(0, 0, 14)
	serve(httptest.NewRecorder(), h, "POST", "/loans/a1/renew")
	w := httptest.NewRecorder()
	serve(w, h, "POST", "/loans/a1/renew")
	if got := decode[loans.Loan](t, w); !got.Due.Equal(clock.AddDate(0, 0, 28)) {
		t.Errorf("due %v, want 28 days after the click", got.Due)
	}
}

func TestALateToolIsStillLate(t *testing.T) {
	var clock time.Time
	h := shed(&clock)
	clock = monday.AddDate(0, 0, 14+20)
	w := httptest.NewRecorder()
	serve(w, h, "POST", "/loans/a1/renew")
	if got := decode[loans.Loan](t, w); !got.Due.Before(clock) {
		t.Errorf("due %v, want a day that has passed", got.Due)
	}
}

func TestTheListChangesAfterTheLock(t *testing.T) {
	h := shed(new(time.Time))
	w := httptest.NewRecorder()
	serve(meanwhile{w, func() {
		serve(httptest.NewRecorder(), h, "POST", "/loans/a1/renew")
	}}, h, "GET", "/members/kim/loans")
	got := decode[[]loans.Loan](t, w)
	if len(got) != 2 || got[0].ID != "a1" || !got[0].Due.After(got[1].Due) {
		t.Errorf("got %+v, want a renewal in the middle of the list", got)
	}
}

// renew answers with a copy made under the lock, so nothing can change it.
func TestTheRenewedLoanIsACopy(t *testing.T) {
	h := shed(new(time.Time))
	w := httptest.NewRecorder()
	serve(meanwhile{w, func() {
		serve(httptest.NewRecorder(), h, "POST", "/loans/a1/renew")
	}}, h, "POST", "/loans/a1/renew")
	if got := decode[loans.Loan](t, w); got.Renewals != 1 {
		t.Errorf("got %+v, want the first renewal only", got)
	}
}
